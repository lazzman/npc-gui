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

static BOOL npcTrayPanelProcess = NO;
static BOOL (*npcOriginalSetActivationPolicy)(id, SEL, NSApplicationActivationPolicy) = NULL;

static BOOL npcSetActivationPolicy(id self, SEL selector, NSApplicationActivationPolicy policy) {
	if (npcTrayPanelProcess && policy == NSApplicationActivationPolicyRegular) {
		policy = NSApplicationActivationPolicyAccessory;
	}
	return npcOriginalSetActivationPolicy(self, selector, policy);
}

static void npcPrepareTrayPanel(void) {
	@autoreleasepool {
		npcTrayPanelProcess = YES;
		SEL selector = @selector(setActivationPolicy:);
		Method method = class_getInstanceMethod([NSApplication class], selector);
		if (method != NULL && npcOriginalSetActivationPolicy == NULL) {
			npcOriginalSetActivationPolicy = (BOOL (*)(id, SEL, NSApplicationActivationPolicy))method_getImplementation(method);
			method_setImplementation(method, (IMP)npcSetActivationPolicy);
		}
		NSApplication *application = [NSApplication sharedApplication];
		if (npcOriginalSetActivationPolicy != NULL) {
			npcOriginalSetActivationPolicy(application, selector, NSApplicationActivationPolicyAccessory);
		}
	}
}

static void npcPlacePanel(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		NSPoint pointer = [NSEvent mouseLocation];
		NSScreen *target = [NSScreen mainScreen];
		for (NSScreen *screen in [NSScreen screens]) {
			if (NSPointInRect(pointer, screen.frame)) {
				target = screen;
				break;
			}
		}
		NSRect area = NSInsetRect(target.visibleFrame, 6, 6);
		for (NSWindow *window in [NSApp windows]) {
			if (![window.title isEqualToString:@"NPC GUI · 连接面板"]) continue;
			CGFloat left = pointer.x - NSWidth(window.frame) / 2;
			left = MAX(NSMinX(area), MIN(left, NSMaxX(area) - NSWidth(window.frame)));
			[window setFrameTopLeftPoint:NSMakePoint(left, NSMaxY(area))];
			[window setHasShadow:YES];
			[window.contentView setWantsLayer:YES];
			window.contentView.layer.cornerRadius = 14;
			window.contentView.layer.masksToBounds = YES;
			[window setOpaque:NO];
			[window setBackgroundColor:[NSColor clearColor]];
			break;
		}
	});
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

import (
	"context"
	"sync"
)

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

func positionPanel(_ context.Context, _, _ int) {
	C.npcPlacePanel()
}

func prepareTrayPanelApp() {
	C.npcPrepareTrayPanel()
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
