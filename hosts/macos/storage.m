#import <AppKit/AppKit.h>
#import "storage.h"

// Imports what the player chose into a folder below root. Returns an
// allocated error message, or NULL and that folder's allocated path.
extern char *pd_import(char *chosen, char *root, char **imported);
extern int pd_game_ready(char *folder);
extern char *pd_launcher_prepare(char *source, char *state, char **data);
extern int pd_launcher_fullscreen(char *state);
extern int pd_launcher_save_fullscreen(char *state, int on);

static NSString *const folderPreference=@"GameFolder";

static BOOL pd_valid_game_folder(NSString *folder) {
    return folder.length && pd_game_ready((char *)folder.fileSystemRepresentation);
}
BOOL pf_storage_prepare(NSString **data,NSString **state,NSError **error) {
    NSFileManager *fm=NSFileManager.defaultManager;
    NSURL *base=[fm URLForDirectory:NSApplicationSupportDirectory inDomain:NSUserDomainMask
                    appropriateForURL:nil create:YES error:error];
    if (!base) return NO;
    NSString *root=[base.path stringByAppendingPathComponent:@"Pinball Dreams"];
    *state=[root stringByAppendingPathComponent:@"State"];
    if (![fm createDirectoryAtPath:*state withIntermediateDirectories:YES
                        attributes:@{NSFilePosixPermissions:@0700} error:error]) return NO;
    NSString *saved=[NSUserDefaults.standardUserDefaults stringForKey:folderPreference];
    NSString *env=NSProcessInfo.processInfo.environment[@"PD_GAME_DIR"];
    NSString *standard=[root stringByAppendingPathComponent:@"Data"];
    BOOL choose=([NSEvent modifierFlags] & NSEventModifierFlagOption)!=0;
    NSString *folder=env.length ? env : nil;
    if (!folder && !choose) {
        if (pd_valid_game_folder(saved)) { *data=saved; return YES; }
        if (pd_valid_game_folder(standard)) { *data=standard; return YES; }
    }
    while (YES) {
        if (!folder) {
            NSOpenPanel *panel=[NSOpenPanel openPanel];
            panel.canChooseDirectories=YES; panel.canChooseFiles=YES; panel.allowsMultipleSelection=NO;
            panel.message=@"Choose the game's DOS or CD folder, a GOG installation or the GOG installer.";
            panel.prompt=@"Choose";
            if ([panel runModal]!=NSModalResponseOK) return NO;
            folder=panel.URL.path;
        }
        if (pd_valid_game_folder(folder)) {
            if (!env.length) [NSUserDefaults.standardUserDefaults setObject:folder forKey:folderPreference];
            *data=folder;
            return YES;
        }
        char *path=NULL;
        char *failure=pd_import((char *)folder.fileSystemRepresentation,(char *)root.fileSystemRepresentation,&path);
        if (!failure) {
            NSString *imported=[fm stringWithFileSystemRepresentation:path length:strlen(path)];
            free(path);
            if (!env.length) [NSUserDefaults.standardUserDefaults setObject:imported forKey:folderPreference];
            *data=imported;
            return YES;
        }
        NSAlert *alert=[NSAlert new];
        alert.messageText=@"Could not import Pinball Dreams";
        alert.informativeText=[NSString stringWithUTF8String:failure];
        free(failure);
        folder=nil;
        [alert runModal];
    }
}
NSString *pf_launcher_directory(void) {
    const char *value=getenv("RECOMPLAUNCHER_DATA");
    return value && *value ? [NSString stringWithUTF8String:value] : nil;
}
// Under the launcher the imported game, saves and settings.ini all live in
// its folder.
BOOL pf_storage_prepare_launcher(NSString *root,NSString *source,NSString *resources,
                                 NSString **data,NSString **state,NSError **error) {
    (void)resources;
    char *path=NULL;
    char *failure=pd_launcher_prepare((char *)(source.length ? source.fileSystemRepresentation : ""),
                                      (char *)root.fileSystemRepresentation,&path);
    if (failure) {
        if (error) *error=[NSError errorWithDomain:@"PinballDreams" code:1
            userInfo:@{NSLocalizedDescriptionKey:[NSString stringWithUTF8String:failure] ?: @"The game could not be imported"}];
        free(failure);
        return NO;
    }
    *data=[NSFileManager.defaultManager stringWithFileSystemRepresentation:path length:strlen(path)];
    free(path);
    *state=root;
    return YES;
}
BOOL pf_launcher_fullscreen(NSString *state,BOOL *fullscreen) {
    int on=pd_launcher_fullscreen((char *)state.fileSystemRepresentation);
    if (on<0) return NO;
    *fullscreen=on!=0;
    return YES;
}
BOOL pf_launcher_save_fullscreen(NSString *state,BOOL fullscreen) {
    return pd_launcher_save_fullscreen((char *)state.fileSystemRepresentation,fullscreen)!=0;
}
