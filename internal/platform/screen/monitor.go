package screen

import (
	"fmt"
	"image"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/caio-machado/cdtam/internal/apperr"
)

type Monitors []Monitor

type Monitor struct {
	Index      int
	DeviceName string
	Primary    bool
	Bounds     image.Rectangle
	WorkArea   image.Rectangle
}

func (m *Monitor) Identify(arg string) bool {
	arg = strings.TrimPrefix(strings.TrimSpace(arg), `\\.\`)
	if strings.EqualFold(arg, m.DeviceName) {
		return true
	}

	if index, err := strconv.Atoi(arg); err == nil {
		if index == m.Index {
			return true
		}
	}
	return false
}

func (m *Monitors) Primary() (Monitor, error) {
	for _, mon := range *m {
		if mon.Primary {
			return mon, nil
		}
	}
	return Monitor{}, apperr.New(apperr.NotFound, "screen.Monitors.Primary", "no primary monitor found")
}

func (m *Monitors) Get(arg string) (Monitor, error) {
	for _, mon := range *m {
		if mon.Identify(arg) {
			return mon, nil
		}
	}
	return Monitor{}, apperr.Newf(apperr.NotFound, "screen.Monitors.Get",
		"monitor %q not found; run \"cdtam monitors\" to list available monitors", arg)
}

func (m *Monitors) Display(w io.Writer) error {
	tabw := tabwriter.NewWriter(w, 0, 0, 5, ' ', 0)

	fmt.Fprintln(tabw, "INDEX\tDEVICE\tPRIMARY\tPOSITION\tBOUNDS\tWORK AREA")
	for _, mon := range *m {
		bou := fmt.Sprintf("%dx%d", mon.Bounds.Dx(), mon.Bounds.Dy())
		wor := fmt.Sprintf("%dx%d", mon.WorkArea.Dx(), mon.WorkArea.Dy())
		pos := fmt.Sprintf("%d,%d", mon.Bounds.Min.X, mon.Bounds.Min.Y)
		p := ""
		if mon.Primary {
			p = "*"
		}
		fmt.Fprintf(tabw, "%d\t%s\t%s\t%s\t%s\t%s\n", mon.Index, mon.DeviceName, p, pos, bou, wor)
	}

	return tabw.Flush()
}
