package win32

import (
	"unsafe"

	"github.com/caio-machado/cdtam/internal/apperr"
	"golang.org/x/sys/windows"
)

var libGdi32 = windows.NewLazySystemDLL("gdi32.dll")

var (
	funcCreateCompatibleDC     = libGdi32.NewProc("CreateCompatibleDC")
	funcDeleteDC               = libGdi32.NewProc("DeleteDC")
	funcCreateCompatibleBitmap = libGdi32.NewProc("CreateCompatibleBitmap")
	funcSelectObject           = libGdi32.NewProc("SelectObject")
	funcDeleteObject           = libGdi32.NewProc("DeleteObject")
	funcBitBlt                 = libGdi32.NewProc("BitBlt")
	funcGetDIBits              = libGdi32.NewProc("GetDIBits")
)

func CreateCompatibleDC(hdc HDC) (HDC, error) {
	r, _, err := funcCreateCompatibleDC.Call(uintptr(hdc))
	if r == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.CreateCompatibleDC", err)
	}
	return HDC(r), nil
}

func DeleteDC(hdc HDC) error {
	r, _, err := funcDeleteDC.Call(uintptr(hdc))
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.DeleteDC", err)
	}
	return nil
}

func CreateCompatibleBitmap(hdc HDC, cx, cy int32) (HBITMAP, error) {
	r, _, err := funcCreateCompatibleBitmap.Call(uintptr(hdc), uintptr(cx), uintptr(cy))
	if r == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.CreateCompatibleBitmap", err)
	}
	return HBITMAP(r), nil
}

func SelectObject(hdc HDC, h HGDIOBJ) (HGDIOBJ, error) {
	r, _, err := funcSelectObject.Call(uintptr(hdc), uintptr(h))
	if r == 0 || r == HGDI_ERROR {
		return 0, apperr.Wrap(apperr.Platform, "win32.SelectObject", err)
	}
	return HGDIOBJ(r), nil
}

func DeleteObject(ho HGDIOBJ) error {
	r, _, err := funcDeleteObject.Call(uintptr(ho))
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.DeleteObject", err)
	}
	return nil
}

func BitBlt(hdc HDC, x, y, cx, cy int32, hdcSrc HDC, x1, y1 int32, rop DWORD) error {
	r, _, err := funcBitBlt.Call(
		uintptr(hdc),
		uintptr(x),
		uintptr(y),
		uintptr(cx),
		uintptr(cy),
		uintptr(hdcSrc),
		uintptr(x1),
		uintptr(y1),
		uintptr(rop),
	)
	if r == 0 {
		return apperr.Wrap(apperr.Platform, "win32.BitBlt", err)
	}
	return nil
}

func GetDIBits(hdc HDC, hbm HBITMAP, start uint32, cLines uint32, lpvBits unsafe.Pointer, lpbmi unsafe.Pointer, usage uint32) (int32, error) {
	r, _, err := funcGetDIBits.Call(
		uintptr(hdc),
		uintptr(hbm),
		uintptr(start),
		uintptr(cLines),
		uintptr(lpvBits),
		uintptr(lpbmi),
		uintptr(usage),
	)
	if r == 0 {
		return 0, apperr.Wrap(apperr.Platform, "win32.GetDIBits", err)
	}

	return int32(r), nil
}
