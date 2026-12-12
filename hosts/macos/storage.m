#import <AppKit/AppKit.h>
#import "storage.h"

// The importer returns an allocated error message or NULL on success.
extern char *pd_import_new(const char *source, const char *destination);

static NSString *const folderPreference=@"GameFolder";

static NSString *child(NSString *folder,NSString *name) {
    for (NSString *entry in [NSFileManager.defaultManager contentsOfDirectoryAtPath:folder error:nil])
        if ([entry caseInsensitiveCompare:name]==NSOrderedSame)
            return [folder stringByAppendingPathComponent:entry];
    return nil;
}
static BOOL has(NSString *folder,NSString *sub,NSString *file) {
    NSString *dir=child(folder,sub);
    return dir && child(dir,file);
}
static BOOL pd_valid_game_folder(NSString *folder) {
    return folder && (has(folder,@"DREAMS1",@"PD.PDA") || has(folder,@"DREAMS1",@"PD.EXE"))
                  && (has(folder,@"DREAMS2",@"PD2.PDA") || has(folder,@"DREAMS2",@"PD2.EXE"));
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
    if (pd_valid_game_folder(env)) { *data=env; return YES; }
    NSString *imported=[root stringByAppendingPathComponent:@"Data"];
    if (pd_valid_game_folder(imported)) { *data=imported; return YES; }
    NSString *folder=pd_valid_game_folder(saved) ? saved : nil;
    while (YES) {
        if (!folder) {
            NSOpenPanel *panel=[NSOpenPanel openPanel];
            panel.canChooseDirectories=YES; panel.canChooseFiles=NO; panel.allowsMultipleSelection=NO;
            panel.message=@"Choose your Pinball Dreams Deluxe CD folder, GOG installation or imported data.";
            panel.prompt=@"Choose";
            if ([panel runModal]!=NSModalResponseOK) return NO;
            folder=panel.URL.path;
        }
        // Already imported folders can be used in place.
        if (has(folder,@"DREAMS1",@"PD.PDA") && has(folder,@"DREAMS2",@"PD2.PDA")) {
            [NSUserDefaults.standardUserDefaults setObject:folder forKey:folderPreference];
            *data=folder;
            return YES;
        }
        char *failure=pd_import_new(folder.fileSystemRepresentation,imported.fileSystemRepresentation);
        if (!failure) {
            [NSUserDefaults.standardUserDefaults setObject:imported forKey:folderPreference];
            *data=imported;
            return YES;
        }
        NSAlert *alert=[NSAlert new];
        alert.messageText=@"Could not import Pinball Dreams Deluxe";
        alert.informativeText=[NSString stringWithUTF8String:failure];
        free(failure);
        folder=nil;
        [alert runModal];
    }
}
NSString *pf_launcher_directory(void) { return nil; }
BOOL pf_storage_prepare_launcher(NSString *root,NSString *source,NSString *resources,
                                 NSString **data,NSString **state,NSError **error) {
    (void)root; (void)source; (void)resources; (void)data; (void)state; (void)error;
    return NO;
}
BOOL pf_launcher_fullscreen(NSString *state,BOOL *fullscreen) { (void)state; (void)fullscreen; return NO; }
BOOL pf_launcher_save_fullscreen(NSString *state,BOOL fullscreen) { (void)state; (void)fullscreen; return NO; }
