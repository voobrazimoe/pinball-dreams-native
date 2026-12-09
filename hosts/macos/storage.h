#import <Foundation/Foundation.h>
/* data: the folder of the player's Pinball Dreams Deluxe that holds DREAMS1
   and DREAMS2 (chosen once, remembered); state: Application Support. */
BOOL pf_storage_prepare(NSString **data,NSString **state,NSError **error);
BOOL pd_valid_game_folder(NSString *folder);
/* Kept for the shared host code; Pinball Dreams has no launcher folder yet. */
NSString *pf_launcher_directory(void);
BOOL pf_storage_prepare_launcher(NSString *root,NSString *source,NSString *resources,
                                 NSString **data,NSString **state,NSError **error);
BOOL pf_launcher_fullscreen(NSString *state,BOOL *fullscreen);
BOOL pf_launcher_save_fullscreen(NSString *state,BOOL fullscreen);
