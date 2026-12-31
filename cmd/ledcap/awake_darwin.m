#import <Foundation/Foundation.h>

static id<NSObject> activity;

void setStayAwake(int on) {
	@synchronized ([NSProcessInfo class]) {
		if (on && activity == nil) {
			activity = [[NSProcessInfo processInfo]
				beginActivityWithOptions:NSActivityUserInitiated | NSActivityLatencyCritical
				                  reason:@"A playlist or countdown is running on the cap"];
		} else if (!on && activity != nil) {
			[[NSProcessInfo processInfo] endActivity:activity];
			activity = nil;
		}
	}
}
