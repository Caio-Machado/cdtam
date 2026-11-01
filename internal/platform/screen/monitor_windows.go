package screen

import (
	"image"
	"runtime"
	"strings"
	"unsafe"

	"github.com/caio-machado/cdtam/internal/apperr"
	"github.com/caio-machado/cdtam/internal/sys/win32"
	"golang.org/x/sys/windows"
)

type enumState struct {
	index    int
	monitors Monitors
}

var enumMonitorsCB = windows.NewCallback(enumMonitorsProc)

func enumMonitorsProc(hMonitor uintptr, _ uintptr, _ uintptr, dwData uintptr) uintptr {
	st := (*enumState)(unsafe.Pointer(dwData))
	handle := win32.HMONITOR(hMonitor)

	var info win32.MonitorInfoEx
	info.CbSize = uint32(unsafe.Sizeof(win32.MonitorInfoEx{}))
	if err := win32.GetMonitorInfoW(handle, &info); err != nil {
		return 1
	}

	var monitor Monitor
	deviceName := windows.UTF16ToString(info.SzDevice[:])
	monitor.Index = st.index
	monitor.DeviceName = strings.TrimPrefix(deviceName, `\\.\`)
	monitor.Primary = info.DwFlags&win32.MONITORINFOF_PRIMARY != 0
	monitor.Bounds = image.Rect(
		int(info.RcMonitor.Left),
		int(info.RcMonitor.Top),
		int(info.RcMonitor.Right),
		int(info.RcMonitor.Bottom),
	)
	monitor.WorkArea = image.Rect(
		int(info.RcWork.Left),
		int(info.RcWork.Top),
		int(info.RcWork.Right),
		int(info.RcWork.Bottom),
	)
	st.index++
	st.monitors = append(st.monitors, monitor)
	return 1
}

func ListMonitors() (Monitors, error) {
	st := &enumState{}
	err := win32.EnumDisplayMonitors(0, 0, enumMonitorsCB, uintptr(unsafe.Pointer(st)))
	runtime.KeepAlive(st)
	if err != nil {
		return nil, apperr.Wrap(apperr.Platform, "screen.ListMonitors", err)
	}

	return st.monitors, nil
}
