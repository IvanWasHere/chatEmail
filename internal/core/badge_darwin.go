//go:build darwin

package core

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>

static void mm_set_badge(const char *label) {
	NSString *s = label ? [NSString stringWithUTF8String:label] : nil;
	if (s != nil && [s length] == 0) s = nil;
	dispatch_async(dispatch_get_main_queue(), ^{
		if (NSApp != nil) [[NSApp dockTile] setBadgeLabel:s];
	});
}
*/
import "C"

import "unsafe"

// setDockBadge shows the unread count on the macOS dock icon.
func setDockBadge(label string) {
	cs := C.CString(label)
	defer C.free(unsafe.Pointer(cs))
	C.mm_set_badge(cs) // NSString copies the bytes before the async block runs
}
