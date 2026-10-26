package clipboard

import (
	"runtime"
	"unsafe"

	"github.com/caio-machado/cdtam/internal/apperr"
	"github.com/caio-machado/cdtam/internal/sys/win32"
	"golang.org/x/sys/windows"
)

func WriteToClipboard(width, height int, bgra []byte) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hInstance, err := win32.GetModuleHandleW(nil)
	if err != nil {
		return apperr.Wrap(apperr.Platform, "clipboard.WriteToClipboard", err)
	}

	className, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		return apperr.Wrap(apperr.Platform, "clipboard.WriteToClipboard", err)
	}

	wndHandle, err := win32.CreateWindowExW(0, className, nil, 0, 0, 0, 0, 0, win32.HWND(win32.HWND_MESSAGE), 0, hInstance, nil)
	if err != nil {
		return apperr.Wrap(apperr.Platform, "clipboard.WriteToClipboard", err)
	}
	defer win32.DestroyWindow(wndHandle)

	err = win32.OpenClipboard(wndHandle)
	if err != nil {
		return apperr.Wrap(apperr.Busy, "clipboard.WriteToClipboard", err)
	}
	defer win32.CloseClipboard()

	err = win32.EmptyClipboard()
	if err != nil {
		return apperr.Wrap(apperr.Platform, "clipboard.WriteToClipboard", err)
	}

	infoHeader := win32.NewBitmapInfoHeader(width, height)

	headerSize := int(unsafe.Sizeof(infoHeader))
	memSize := len(bgra) + headerSize

	hMem := win32.GlobalAlloc(win32.GMEM_MOVEABLE, uintptr(memSize))
	if hMem == 0 {
		return apperr.New(apperr.Platform, "clipboard.WriteToClipboard", "globalalloc failed")
	}

	ptr := win32.GlobalLock(hMem)
	if ptr == nil {
		win32.GlobalFree(hMem)
		return apperr.New(apperr.Platform, "clipboard.WriteToClipboard", "globallock failed")
	}

	base := unsafe.Pointer(ptr)
	*(*win32.BitmapInfoHeader)(base) = infoHeader
	destSlice := unsafe.Slice((*byte)(unsafe.Add(base, headerSize)), len(bgra))
	copy(destSlice, bgra)

	win32.GlobalUnlock(hMem)
	_, err = win32.SetClipboardData(win32.CF_DIB, win32.HANDLE(hMem))
	if err != nil {
		win32.GlobalFree(hMem)
		return apperr.Wrap(apperr.Platform, "clipboard.WriteToClipboard", err)
	}

	return nil
}
