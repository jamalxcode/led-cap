#import <AppKit/AppKit.h>

extern void goCheckForUpdates(void);

@interface LCUpdateTarget : NSObject
- (void)check:(id)sender;
@end

@implementation LCUpdateTarget
- (void)check:(id)sender { goCheckForUpdates(); }
@end

static LCUpdateTarget *updateTarget;

// addUpdateMenuItem puts "Check for Updates…" under "About LED Cap" in the
// app menu, where Mac apps keep it. Fyne only places About and Settings there.
void addUpdateMenuItem(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSMenu *app = [[[NSApp mainMenu] itemAtIndex:0] submenu];
		if (app == nil) return;
		NSMenuItem *about = nil, *update = nil;
		for (NSMenuItem *it in app.itemArray) {
			if ([it.title isEqualToString:@"About"]) it.title = @"About LED Cap";
			if ([it.title isEqualToString:@"About LED Cap"]) about = it;
			if ([it.title isEqualToString:@"Check for Updates…"]) update = it;
		}
		if (update == nil) {
			if (updateTarget == nil) updateTarget = [LCUpdateTarget new];
			update = [[NSMenuItem alloc] initWithTitle:@"Check for Updates…" action:@selector(check:) keyEquivalent:@""];
			update.target = updateTarget;
		} else {
			[app removeItem:update];
		}
		// Standard order: About, Check for Updates…, Settings…
		NSInteger at = about ? [app indexOfItem:about] + 1 : 0;
		[app insertItem:update atIndex:at];
	});
}
