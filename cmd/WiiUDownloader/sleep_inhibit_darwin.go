//go:build darwin

package main

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <stdlib.h>
#include <IOKit/pwr_mgt/IOPMLib.h>
#include <CoreFoundation/CoreFoundation.h>

static IOPMAssertionID assertionID = 0;

int inhibitSleep(const char *reason) {
	if (assertionID != 0) {
		return 0;
	}
	CFStringRef reasonStr = CFStringCreateWithCString(kCFAllocatorDefault, reason, kCFStringEncodingUTF8);
	IOReturn result = IOPMAssertionCreateWithName(
		kIOPMAssertionTypePreventUserIdleSystemSleep,
		kIOPMAssertionLevelOn,
		reasonStr,
		&assertionID
	);
	CFRelease(reasonStr);
	return (result == kIOReturnSuccess) ? 0 : -1;
}

int uninhibitSleep() {
	if (assertionID == 0) {
		return 0;
	}
	IOReturn result = IOPMAssertionRelease(assertionID);
	assertionID = 0;
	return (result == kIOReturnSuccess) ? 0 : -1;
}
*/
import "C"

import (
	"log"
	"unsafe"
)

func platformInhibitSleep() {
	reason := C.CString("WiiUDownloader: Download in progress")
	defer C.free(unsafe.Pointer(reason))
	result := C.inhibitSleep(reason)
	if result != 0 {
		log.Println("Failed to inhibit system sleep")
	}
}

func platformUninhibitSleep() {
	result := C.uninhibitSleep()
	if result != 0 {
		log.Println("Failed to release sleep inhibition")
	}
}
