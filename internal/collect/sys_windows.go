//go:build windows

package collect

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/maxb1906/socle/v2/winutil"
	"golang.org/x/sys/windows"
)

type winSys struct{}

// NewSystem renvoie l'accès système Windows.
func NewSystem() System { return winSys{} }

type wmiPnP struct {
	Name                   string
	PNPClass               string
	DeviceID               string
	Manufacturer           string
	ConfigManagerErrorCode uint32
	Present                bool
}

func (winSys) PnP() ([]PnPDevice, error) {
	var rows []wmiPnP
	q := "SELECT Name, PNPClass, DeviceID, Manufacturer, ConfigManagerErrorCode, Present FROM Win32_PnPEntity WHERE PNPClass='Camera' OR PNPClass='Image' OR PNPClass='MEDIA' OR PNPClass='AudioEndpoint' OR PNPClass='Bluetooth'"
	if err := winutil.WMIQuery("", q, &rows); err != nil {
		return nil, err
	}
	var out []PnPDevice
	for _, r := range rows {
		if !r.Present {
			continue
		}
		out = append(out, PnPDevice{Name: r.Name, Class: r.PNPClass, ID: r.DeviceID, Manufacturer: r.Manufacturer, ErrorCode: int(r.ConfigManagerErrorCode)})
	}
	return out, nil
}

func (winSys) ServiceRunning(name string) (bool, error) {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, err
	}
	defer windows.CloseServiceHandle(m)
	n, _ := windows.UTF16PtrFromString(name)
	s, err := windows.OpenService(m, n, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false, err
	}
	defer windows.CloseServiceHandle(s)
	var st windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(s, &st); err != nil {
		return false, err
	}
	return st.CurrentState == windows.SERVICE_RUNNING, nil
}

func (winSys) AppDirs() map[string][]string {
	local, roam := os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA")
	j := func(p ...string) string { return filepath.Join(p...) }
	m := map[string][]string{
		"Teams":           {j(local, "Packages", "MSTeams_8wekyb3d8bbwe", "LocalCache", "Microsoft", "MSTeams")},
		"Teams (classic)": {j(roam, "Microsoft", "Teams")},
		"Zoom":            {j(roam, "Zoom")},
		"Webex":           {j(local, "WebEx"), j(local, "CiscoSpark")},
	}
	for k, v := range m {
		var keep []string
		for _, d := range v {
			if strings.TrimSpace(d) != "" && filepath.IsAbs(d) {
				keep = append(keep, d)
			}
		}
		m[k] = keep
	}
	return m
}
