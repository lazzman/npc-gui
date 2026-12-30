//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include <stdbool.h>
#include <stdio.h>

extern void npcOnAppReopen(void);
extern void npcOnAppTerminate(void);

static void npcActivateApp(void) {
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
	[NSApp activateIgnoringOtherApps:YES];
#pragma clang diagnostic pop
}

static void npcSetDockVisible(bool visible) {
	if (NSApp == nil) {
		return;
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			if (NSApp == nil) {
				return;
			}
			NSApplicationActivationPolicy target = visible
				? NSApplicationActivationPolicyRegular
				: NSApplicationActivationPolicyAccessory;
			if ([NSApp activationPolicy] != target) {
				[NSApp setActivationPolicy:target];
			}
			if (visible) {
				[NSApp unhide:nil];
				npcActivateApp();
				dispatch_async(dispatch_get_main_queue(), ^{
					@autoreleasepool {
						if (NSApp != nil && [NSApp activationPolicy] == NSApplicationActivationPolicyRegular) {
							npcActivateApp();
						}
					}
				});
			}
		}
	});
}

static BOOL npcApplicationShouldHandleReopen(id self, SEL _cmd, NSApplication *sender, BOOL flag) {
	(void)self;
	(void)_cmd;
	(void)sender;
	if (!flag || (NSApp != nil && [NSApp activationPolicy] != NSApplicationActivationPolicyRegular)) {
		npcOnAppReopen();
	}
	return YES;
}

static void npcInstallReopenHandler(void) {
	if (NSApp == nil) {
		return;
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			if (NSApp == nil) {
				return;
			}
			id delegate = [NSApp delegate];
			if (delegate == nil) {
				return;
			}
			Class cls = [delegate class];
			SEL sel = @selector(applicationShouldHandleReopen:hasVisibleWindows:);
			if (!class_respondsToSelector(cls, sel)) {
				char types[16];
				snprintf(types, sizeof(types), "%s@:@%s", @encode(BOOL), @encode(BOOL));
				if (!class_addMethod(cls, sel, (IMP)npcApplicationShouldHandleReopen, types)) {
					NSLog(@"npc-gui: failed to install applicationShouldHandleReopen:hasVisibleWindows:");
				}
			}
		}
	});
}

static NSApplicationTerminateReply npcApplicationShouldTerminate(id self, SEL _cmd, NSApplication *sender) {
	(void)self;
	(void)_cmd;
	(void)sender;
	npcOnAppTerminate();
	return NSTerminateCancel;
}

static void npcInstallTerminateHandler(void) {
	if (NSApp == nil) {
		return;
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			if (NSApp == nil) {
				return;
			}
			id delegate = [NSApp delegate];
			if (delegate == nil) {
				return;
			}
			Class cls = [delegate class];
			SEL sel = @selector(applicationShouldTerminate:);
			char types[24];
			snprintf(types, sizeof(types), "%s@:@", @encode(NSApplicationTerminateReply));
			class_replaceMethod(cls, sel, (IMP)npcApplicationShouldTerminate, types);
		}
	});
}

static void npcWakeQuit(void) {
	if (NSApp == nil) {
		return;
	}
	dispatch_async(dispatch_get_main_queue(), ^{
		@autoreleasepool {
			if (NSApp == nil) {
				return;
			}
			[NSApp stop:nil];
			[NSApp abortModal];
			NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
			                                    location:NSMakePoint(0, 0)
			                               modifierFlags:0
			                                   timestamp:0
			                                windowNumber:0
			                                     context:nil
			                                     subtype:0
			                                       data1:0
			                                       data2:0];
			if (event != nil) {
				[NSApp postEvent:event atStart:YES];
			}
		}
	});
}
*/
import "C"

import "sync"

var (
	reopenMu         sync.RWMutex
	reopenHandler    func()
	terminateMu      sync.RWMutex
	terminateHandler func()
)

//export npcOnAppReopen
func npcOnAppReopen() {
	reopenMu.RLock()
	fn := reopenHandler
	reopenMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

//export npcOnAppTerminate
func npcOnAppTerminate() {
	terminateMu.RLock()
	fn := terminateHandler
	terminateMu.RUnlock()
	if fn != nil {
		go fn()
	}
}

func setDockVisible(visible bool) {
	C.npcSetDockVisible(C.bool(visible))
}

func installReopenHandler(fn func()) {
	reopenMu.Lock()
	reopenHandler = fn
	reopenMu.Unlock()
	C.npcInstallReopenHandler()
}

func installTerminateHandler(fn func()) {
	terminateMu.Lock()
	terminateHandler = fn
	terminateMu.Unlock()
	C.npcInstallTerminateHandler()
}

func wakeMainLoopForQuit() {
	C.npcWakeQuit()
}
