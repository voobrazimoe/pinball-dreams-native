#import <AppKit/AppKit.h>
#import "storage.h"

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
    return folder && has(folder,@"DREAMS1",@"PD.EXE") && has(folder,@"DREAMS2",@"PD2.EXE");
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
    if (pd_valid_game_folder(saved)) { *data=saved; return YES; }
    while (YES) {
        NSOpenPanel *panel=[NSOpenPanel openPanel];
        panel.canChooseDirectories=YES; panel.canChooseFiles=NO; panel.allowsMultipleSelection=NO;
        panel.message=@"Choose the folder of your Pinball Dreams Deluxe that holds DREAMS1 and DREAMS2.";
        panel.prompt=@"Choose";
        if ([panel runModal]!=NSModalResponseOK) return NO;
        NSString *folder=panel.URL.path;
        if (pd_valid_game_folder(folder)) {
            [NSUserDefaults.standardUserDefaults setObject:folder forKey:folderPreference];
            *data=folder; return YES;
        }
        NSAlert *alert=[NSAlert new];
        alert.messageText=@"Not a Pinball Dreams Deluxe folder";
        alert.informativeText=@"The folder needs DREAMS1/PD.EXE and DREAMS2/PD2.EXE.";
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
