package win32

import (
	"unsafe"

	"github.com/caio-machado/cdtam/internal/apperr"
	"golang.org/x/sys/windows"
)

var libUser32 = windows.NewLazySystemDLL("user32.dll")

var (
	funcGetSystemMetrics    = libUser32.NewProc("GetSystemMetrics")
	funcGetDC               = libUser32.NewProc("GetDC")
	funcReleaseDC           = libUser32.NewProc("ReleaseDC")
	funcGetMonitorInfoW     = libUser32.NewProc("GetMonitorInfoW")
	funcEnumDisplayMonitors = libUser32.NewProc("EnumDisplayMonitors")

	funcCreateWindowExW  = libUser32.NewProc("CreateWindowExW")
	funcDestroyWindow    = libUser32.NewProc("DestroyWindow")
	funcOpenClipboard    = libUser32.NewProc("OpenClipboard")
	funcCloseClipboard   = libUser32.NewProc("CloseClipboard")
	funcSetClipboardData = libUser32.NewProc("SetClipboardData")
	funcEmptyClipboard   = libUser32.NewProc("EmptyClipboard")

	funcSetProcessDpiAwarenessContext = libUser32.NewProc("SetProcessDpiAwarenessContext")
)

func GetSystemMetrics(nIndex int32) int32 {
	metric, _, _ := funcGetSystemMetrics.Call(uintptr(nIndex))
	return int32(metric)
}

func GetDC(hWnd HWND) (HDC, error) {
	r, _, err := funcGetDC.Call(uintptr(hWnd))
	if r == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.GetDC", err)
	}
	return HDC(r), nil
}

func ReleaseDC(hWnd HWND, hDc HDC) error {
	r, _, err := funcReleaseDC.Call(uintptr(hWnd), uintptr(hDc))
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.ReleaseDC", err)
	}

	return nil
}

func GetMonitorInfoW(hMonitor HMONITOR, lpmi *MonitorInfoEx) error {
	r, _, err := funcGetMonitorInfoW.Call(uintptr(hMonitor), uintptr(unsafe.Pointer(lpmi)))
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.GetMonitorInfoW", err)
	}
	return nil
}

//go:uintptrescapes
func EnumDisplayMonitors(hdc HDC, lprcClip uintptr, lpfnEnum uintptr, dwData uintptr) error {
	r, _, err := funcEnumDisplayMonitors.Call(
		uintptr(hdc),
		lprcClip,
		uintptr(lpfnEnum),
		dwData,
	)
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.EnumDisplayMonitors", err)
	}
	return nil
}

func CreateWindowExW(dwExStyle uint32, lpClassName, lpWindowName *uint16, dwStyle uint32, X, Y, nWidth, nHeight int32, hWndParent HWND, hMenu HMENU, hInstance HINSTANCE, lpParam unsafe.Pointer) (HWND, error) {
	wndHandle, _, err := funcCreateWindowExW.Call(
		uintptr(dwExStyle),
		uintptr(unsafe.Pointer(lpClassName)),
		uintptr(unsafe.Pointer(lpWindowName)),
		uintptr(dwStyle),
		uintptr(X),
		uintptr(Y),
		uintptr(nWidth),
		uintptr(nHeight),
		uintptr(hWndParent),
		uintptr(hMenu),
		uintptr(hInstance),
		uintptr(lpParam),
	)
	if wndHandle == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.CreateWindowExW", err)
	}
	return HWND(wndHandle), nil
}

func DestroyWindow(hWnd HWND) error {
	r, _, err := funcDestroyWindow.Call(uintptr(hWnd))
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.DestroyWindow", err)
	}
	return nil
}

func OpenClipboard(hWndNewOwner HWND) error {
	r, _, err := funcOpenClipboard.Call(uintptr(hWndNewOwner))
	if r == 0 {
		return apperr.Wrap(apperr.Busy, "win32.OpenClipboard", err)
	}
	return nil
}

func CloseClipboard() error {
	r, _, err := funcCloseClipboard.Call()
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.CloseClipboard", err)
	}
	return nil
}

func EmptyClipboard() error {
	r, _, err := funcEmptyClipboard.Call()
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.EmptyClipboard", err)
	}
	return nil
}

func SetClipboardData(uFormat uint32, hMem HANDLE) (HANDLE, error) {
	r, _, err := funcSetClipboardData.Call(uintptr(uFormat), uintptr(hMem))
	if r == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.SetClipboardData", err)
	}
	return HANDLE(r), nil
}

func SetProcessDpiAwarenessContext(value uintptr) error {
	r, _, err := funcSetProcessDpiAwarenessContext.Call(value)
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.SetProcessDpiAwarenessContext", err)
	}
	return nil
}
