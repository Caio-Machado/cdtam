package win32

import (
	"unsafe"

	"github.com/caio-machado/cdtam/internal/apperr"
	"golang.org/x/sys/windows"
)

var libKernel32 = windows.NewLazySystemDLL("kernel32.dll")

var (
	funcGetModuleHandleW = libKernel32.NewProc("GetModuleHandleW")
	funcGlobalAlloc      = libKernel32.NewProc("GlobalAlloc")
	funcGlobalLock       = libKernel32.NewProc("GlobalLock")
	funcGlobalUnlock     = libKernel32.NewProc("GlobalUnlock")
	funcGlobalFree       = libKernel32.NewProc("GlobalFree")
)

func GetModuleHandleW(lpModuleName *uint16) (HINSTANCE, error) {
	r, _, err := funcGetModuleHandleW.Call(uintptr(unsafe.Pointer(lpModuleName)))
	if r == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.GetModuleHandleW", err)
	}
	return HINSTANCE(r), nil
}

func GlobalAlloc(uFlags uint32, dwBytes uintptr) HGLOBAL {
	r, _, _ := funcGlobalAlloc.Call(uintptr(uFlags), dwBytes)
	return HGLOBAL(r)
}

func GlobalLock(hMem HGLOBAL) unsafe.Pointer {
	r, _, _ := funcGlobalLock.Call(uintptr(hMem))
	return unsafe.Pointer(r)
}

func GlobalUnlock(hMem HGLOBAL) bool {
	r, _, _ := funcGlobalUnlock.Call(uintptr(hMem))
	return r != 0
}

func GlobalFree(hMem HGLOBAL) HGLOBAL {
	r, _, _ := funcGlobalFree.Call(uintptr(hMem))
	return HGLOBAL(r)
}
