// Package collect relève l'état audio, caméra et visio du poste. La lecture
// du registre passe par winutil.Registry (faux en mémoire dans les tests) ;
// seuls WMI, l'état des services et les dossiers de profil dépendent de
// Windows (System).
package collect

import (
	"encoding/binary"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/socle/v2/winutil"
)

// Endpoint est un point de terminaison audio (MMDevices).
type Endpoint struct {
	ID             string `json:"id"`
	Flow           string `json:"flow"` // render | capture
	Name           string `json:"name"`
	Device         string `json:"device,omitempty"`
	State          string `json:"state"` // active | disabled | notpresent | unplugged
	FormFactor     int    `json:"form_factor"`
	Bluetooth      bool   `json:"bluetooth,omitempty"`
	HandsFree      bool   `json:"hands_free,omitempty"`
	DefaultConsole bool   `json:"default_console,omitempty"`
	DefaultComms   bool   `json:"default_comms,omitempty"`
}

// PnPDevice est un périphérique multimédia (WMI Win32_PnPEntity).
type PnPDevice struct {
	Name         string `json:"name"`
	Class        string `json:"class"`
	ID           string `json:"id"`
	Manufacturer string `json:"manufacturer,omitempty"`
	ErrorCode    int    `json:"error_code"`
}

// AppUse est l'usage d'une capacité (caméra, micro) par une application.
type AppUse struct {
	App      string    `json:"app"`
	Packaged bool      `json:"packaged"`
	Allowed  string    `json:"allowed,omitempty"` // Allow | Deny | ""
	LastUsed time.Time `json:"last_used,omitempty"`
	InUse    bool      `json:"in_use,omitempty"`
}

// Privacy est l'état de confidentialité d'une capacité.
type Privacy struct {
	Capability string   `json:"capability"` // webcam | microphone
	Machine    string   `json:"machine,omitempty"`
	User       string   `json:"user,omitempty"`
	Desktop    string   `json:"desktop,omitempty"`
	Policy     int      `json:"policy,omitempty"` // 0 non défini, 1 forcé autorisé, 2 forcé refusé
	Apps       []AppUse `json:"apps,omitempty"`
}

// Service est l'état d'un service Windows.
type Service struct {
	Name    string `json:"name"`
	Start   int    `json:"start"` // 2 auto, 3 manuel, 4 désactivé ; -1 inconnu
	Running *bool  `json:"running,omitempty"`
}

// App est une application de visio.
type App struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	CacheDir  string `json:"cache_dir,omitempty"`
	CacheSize int64  `json:"cache_size,omitempty"`
}

// State est le relevé complet.
type State struct {
	Endpoints []Endpoint        `json:"endpoints"`
	Devices   []PnPDevice       `json:"devices"`
	Privacy   []Privacy         `json:"privacy"`
	Services  []Service         `json:"services"`
	Apps      []App             `json:"apps"`
	Errors    map[string]string `json:"errors,omitempty"`
}

// System donne accès aux parties propres à Windows.
type System interface {
	PnP() ([]PnPDevice, error)
	ServiceRunning(name string) (bool, error)
	AppDirs() map[string][]string // application → dossiers candidats (cache)
}

const mmdev = `SOFTWARE\Microsoft\Windows\CurrentVersion\MMDevices\Audio`

// Clés de propriétés MMDevices.
const (
	pkeyName       = "{a45c254e-df1c-4efd-8020-67d146a850e0},2"
	pkeyDevice     = "{b3f8fa53-0004-438e-9003-51a46e139bfc},6"
	pkeyFormFactor = "{1da5d803-d492-4edd-8c23-e0c0ffee7f0e},0"
)

// FormFactor des points de terminaison (EndpointFormFactor).
const (
	FFSpeakers   = 1
	FFHeadphones = 3
	FFMicrophone = 4
	FFHeadset    = 5
	FFHandset    = 6
)

func stateName(n uint64) string {
	switch n & 0xF {
	case 1:
		return "active"
	case 2:
		return "disabled"
	case 4:
		return "notpresent"
	case 8:
		return "unplugged"
	}
	return "unknown"
}

// roleTime décode la valeur « Role:n » (SYSTEMTIME de la dernière désignation
// comme périphérique par défaut).
func roleTime(v winutil.Value) time.Time {
	b := v.Bin
	if len(b) < 16 {
		return time.Time{}
	}
	u := func(i int) int { return int(binary.LittleEndian.Uint16(b[i*2:])) }
	return time.Date(u(0), time.Month(u(1)), u(3), u(4), u(5), u(6), u(7)*1e6, time.UTC)
}

// Endpoints lit les points de terminaison audio dans le registre.
func Endpoints(r winutil.Registry) ([]Endpoint, error) {
	var out []Endpoint
	var firstErr error
	for _, flow := range []string{"Render", "Capture"} {
		base := mmdev + `\` + flow
		ids, err := r.Subkeys(winutil.HKLM, base)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		var best [3]time.Time
		bestIdx := [3]int{-1, -1, -1}
		for _, id := range ids {
			k := base + `\` + id
			e := Endpoint{ID: id, Flow: strings.ToLower(flow), State: "unknown"}
			if n, ok := winutil.GetInt(r, winutil.HKLM, k, "DeviceState"); ok {
				e.State = stateName(n)
			}
			props := k + `\Properties`
			e.Name, _ = winutil.GetString(r, winutil.HKLM, props, pkeyName)
			e.Device, _ = winutil.GetString(r, winutil.HKLM, props, pkeyDevice)
			if n, ok := winutil.GetInt(r, winutil.HKLM, props, pkeyFormFactor); ok {
				e.FormFactor = int(n)
			}
			if vals, err := r.Values(winutil.HKLM, props); err == nil {
				for _, v := range vals {
					s := strings.ToUpper(v.String())
					if strings.Contains(s, "BTHHFENUM") {
						e.Bluetooth, e.HandsFree = true, true
					} else if strings.Contains(s, "BTHENUM") || strings.Contains(s, "BTHLEDEVICE") {
						e.Bluetooth = true
					}
				}
			}
			out = append(out, e)
			if e.State != "active" {
				continue
			}
			for role := 0; role < 3; role++ {
				v, err := r.Get(winutil.HKLM, k, "Role:"+string(rune('0'+role)))
				if err != nil {
					continue
				}
				if t := roleTime(v); !t.IsZero() && t.After(best[role]) {
					best[role], bestIdx[role] = t, len(out)-1
				}
			}
		}
		if i := bestIdx[0]; i >= 0 {
			out[i].DefaultConsole = true
		}
		if i := bestIdx[2]; i >= 0 {
			out[i].DefaultComms = true
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Flow != out[j].Flow {
			return out[i].Flow > out[j].Flow // render avant capture
		}
		return out[i].State == "active" && out[j].State != "active"
	})
	return out, firstErr
}

const consent = `SOFTWARE\Microsoft\Windows\CurrentVersion\CapabilityAccessManager\ConsentStore\`

// filetime convertit un FILETIME (QWORD) en heure.
func filetime(n uint64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, int64(n-116444736000000000)*100).UTC()
}

// ReadPrivacy lit les autorisations d'une capacité (webcam, microphone).
func ReadPrivacy(r winutil.Registry, capability string) Privacy {
	p := Privacy{Capability: capability}
	k := consent + capability
	p.Machine, _ = winutil.GetString(r, winutil.HKLM, k, "Value")
	p.User, _ = winutil.GetString(r, winutil.HKCU, k, "Value")
	p.Desktop, _ = winutil.GetString(r, winutil.HKCU, k+`\NonPackaged`, "Value")
	pol := map[string]string{"webcam": "LetAppsAccessCamera", "microphone": "LetAppsAccessMicrophone"}[capability]
	if n, ok := winutil.GetInt(r, winutil.HKLM, `SOFTWARE\Policies\Microsoft\Windows\AppPrivacy`, pol); ok {
		p.Policy = int(n)
	}
	read := func(path string, packaged bool) {
		subs, err := r.Subkeys(winutil.HKCU, path)
		if err != nil {
			return
		}
		for _, s := range subs {
			if strings.EqualFold(s, "NonPackaged") {
				continue
			}
			kk := path + `\` + s
			a := AppUse{App: s, Packaged: packaged}
			if !packaged {
				a.App = strings.ReplaceAll(s, "#", `\`)
			}
			a.Allowed, _ = winutil.GetString(r, winutil.HKCU, kk, "Value")
			start, _ := winutil.GetInt(r, winutil.HKCU, kk, "LastUsedTimeStart")
			stop, okStop := winutil.GetInt(r, winutil.HKCU, kk, "LastUsedTimeStop")
			a.LastUsed = filetime(start)
			a.InUse = start > 0 && okStop && stop == 0
			p.Apps = append(p.Apps, a)
		}
	}
	read(k, true)
	read(k+`\NonPackaged`, false)
	sort.SliceStable(p.Apps, func(i, j int) bool { return p.Apps[i].LastUsed.After(p.Apps[j].LastUsed) })
	return p
}

// Services surveillés.
var Watched = []string{"Audiosrv", "AudioEndpointBuilder", "FrameServer", "bthserv"}

// Collect fait le relevé complet.
func Collect(r winutil.Registry, sys System, cacheMax time.Duration) *State {
	s := &State{Errors: map[string]string{}}
	var err error
	if s.Endpoints, err = Endpoints(r); err != nil {
		s.Errors["mmdevices"] = err.Error()
	}
	if s.Devices, err = sys.PnP(); err != nil {
		s.Errors["pnp"] = err.Error()
	}
	for _, c := range []string{"webcam", "microphone"} {
		s.Privacy = append(s.Privacy, ReadPrivacy(r, c))
	}
	for _, name := range Watched {
		sv := Service{Name: name, Start: -1}
		if n, ok := winutil.GetInt(r, winutil.HKLM, `SYSTEM\CurrentControlSet\Services\`+name, "Start"); ok {
			sv.Start = int(n)
		}
		if run, err := sys.ServiceRunning(name); err == nil {
			sv.Running = &run
		}
		if sv.Start >= 0 || sv.Running != nil {
			s.Services = append(s.Services, sv)
		}
	}
	s.Apps = collectApps(sys, cacheMax)
	if len(s.Errors) == 0 {
		s.Errors = nil
	}
	return s
}
