package win32

import (
	"unsafe"
)

const (
	DIB_RGB_COLORS     = 0x00
	SM_XVIRTUALSCREEN  = 76
	SM_YVIRTUALSCREEN  = 77
	SM_CXVIRTUALSCREEN = 78
	SM_CYVIRTUALSCREEN = 79
	ROP                = 0x00CC0020
	HWND_MESSAGE       = ^uintptr(2)
	HGDI_ERROR         = ^uintptr(0)
	GMEM_MOVEABLE      = 0x0002
	CF_DIB             = 8

	MONITORINFOF_PRIMARY = 0x00000001
)

// DPI_AWARENESS_CONTEXT values are pseudo-handles (negative, cast to uintptr).
// https://learn.microsoft.com/en-us/windows/win32/hidpi/dpi-awareness-context
const (
	DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = ^uintptr(3) // (DPI_AWARENESS_CONTEXT)-4
)

const (
	BiPlanes      = 1
	BiBitCount    = 32
	BiCompression = 0
)

type (
	HANDLE    uintptr
	HWND      HANDLE
	HDC       HANDLE
	HGDIOBJ   HANDLE
	HBITMAP   HANDLE
	HMONITOR  HANDLE
	HMODULE   HANDLE
	HMENU     HANDLE
	HINSTANCE HANDLE
	HGLOBAL   HANDLE
	DWORD     uint32
)

type Rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type MonitorInfoEx struct {
	CbSize    uint32
	RcMonitor Rect
	RcWork    Rect
	DwFlags   uint32
	SzDevice  [32]uint16
}

type BitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

func NewBitmapInfoHeader(biWidth, biHeight int) BitmapInfoHeader {
	return BitmapInfoHeader{
		BiSize:        uint32(unsafe.Sizeof(BitmapInfoHeader{})),
		BiWidth:       int32(biWidth),
		BiHeight:      -int32(biHeight),
		BiPlanes:      BiPlanes,
		BiBitCount:    BiBitCount,
		BiCompression: BiCompression,
		BiSizeImage:   uint32(biWidth * biHeight * 4),
	}
}

func NewBitmapInfoHeaderBottomUp(biWidth, biHeight int) BitmapInfoHeader {
	header := NewBitmapInfoHeader(biWidth, biHeight)
	header.BiHeight = int32(biHeight)
	return header
}
