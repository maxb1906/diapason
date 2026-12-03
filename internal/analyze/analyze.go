// Package analyze tire les constats du relevé audio/visio (pur Go).
package analyze

import (
	"fmt"
	"strings"

	"github.com/maxb1906/diapason/internal/collect"
	"github.com/maxb1906/diapason/internal/kit"
	_ "github.com/maxb1906/diapason/internal/loc" // catalogues
	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/report"
)

// Manual sont les résultats des tests interactifs notés par le technicien
// ("ok", "ko" ou vide = non fait).
type Manual struct {
	Mic     string `json:"mic"`
	Camera  string `json:"camera"`
	Speaker string `json:"speaker"`
}

// CacheBig est la taille de cache de visio jugée excessive.
const CacheBig = 1 << 30

// Analyze renvoie les constats.
func Analyze(l i18n.Localizer, s *collect.State, m Manual) []report.Finding {
	f := &kit.Finder{L: l, Source: "diapason"}
	endpoints(f, s)
	devices(f, s)
	privacy(f, s)
	services(f, s)
	apps(f, s)
	manual(f, m)
	if len(f.Out) == 0 {
		f.Add("diapason.ok", report.SevOK, "diapason.f.ok")
	}
	return f.Out
}

func count(s *collect.State, flow, state string) (n int) {
	for _, e := range s.Endpoints {
		if e.Flow == flow && (state == "" || e.State == state) {
			n++
		}
	}
	return n
}

func endpoints(f *kit.Finder, s *collect.State) {
	if s.Errors["mmdevices"] != "" {
		return // lacune signalée par l'appelant
	}
	if count(s, "render", "active") == 0 {
		f.Add("diapason.render.none", report.SevProblem, "diapason.f.render.none")
	}
	if count(s, "capture", "active") == 0 {
		f.Add("diapason.capture.none", report.SevWarning, "diapason.f.capture.none")
	}
	var disabled []string
	for _, e := range s.Endpoints {
		if e.State == "disabled" {
			disabled = append(disabled, e.Name+" ("+e.Device+")")
		}
	}
	if len(disabled) > 0 {
		x := f.Add("diapason.endpoint.disabled", report.SevInfo, "diapason.f.disabled", len(disabled))
		x.Subject = strings.Join(disabled, ", ")
	}
	// Casque Bluetooth en mains-libres : micro BT actif → son « téléphone ».
	for _, e := range s.Endpoints {
		if e.Flow == "capture" && e.State == "active" && e.HandsFree {
			x := f.Add("diapason.bt.handsfree", report.SevWarning, "diapason.f.handsfree", e.Device)
			x.Subject = e.Name
			break
		}
	}
	// Périphérique de communication par défaut différent du périphérique par défaut.
	for _, flow := range []string{"render", "capture"} {
		var cons, comm *collect.Endpoint
		for i := range s.Endpoints {
			e := &s.Endpoints[i]
			if e.Flow != flow {
				continue
			}
			if e.DefaultConsole {
				cons = e
			}
			if e.DefaultComms {
				comm = e
			}
		}
		if cons != nil && comm != nil && cons.ID != comm.ID {
			x := f.Add("diapason.default.split."+flow, report.SevInfo, "diapason.f.split."+flow, label(cons), label(comm))
			x.Evidence = map[string]string{"console": cons.ID, "communications": comm.ID}
		}
	}
}

func label(e *collect.Endpoint) string {
	if e.Device != "" {
		return e.Name + " (" + e.Device + ")"
	}
	return e.Name
}

// Codes du Gestionnaire de périphériques expliqués.
var knownCodes = map[int]bool{1: true, 3: true, 10: true, 12: true, 14: true, 18: true, 19: true, 21: true, 22: true, 24: true, 28: true, 31: true, 32: true, 37: true, 39: true, 43: true, 52: true}

func devices(f *kit.Finder, s *collect.State) {
	cams := 0
	for _, d := range s.Devices {
		if d.Class == "Camera" || d.Class == "Image" {
			cams++
		}
		if d.ErrorCode == 0 || d.ErrorCode == 45 {
			continue
		}
		key := "diapason.code.other"
		if knownCodes[d.ErrorCode] {
			key = fmt.Sprintf("diapason.code.%d", d.ErrorCode)
		}
		sev := report.SevProblem
		if d.ErrorCode == 22 {
			sev = report.SevWarning
		}
		x := f.Add("diapason.device.error", sev, "diapason.f.device.error", d.Name, d.ErrorCode, f.L.T(key))
		x.Subject = d.Name
		x.Evidence = map[string]string{"class": d.Class, "id": d.ID}
	}
	if s.Errors["pnp"] == "" && cams == 0 {
		f.Add("diapason.camera.none", report.SevWarning, "diapason.f.camera.none")
	}
}

func privacy(f *kit.Finder, s *collect.State) {
	for _, p := range s.Privacy {
		c := p.Capability
		switch {
		case p.Policy == 2:
			f.Add("diapason.privacy."+c+".policy", report.SevProblem, "diapason.f.policy."+c)
		case strings.EqualFold(p.Machine, "Deny"):
			f.Add("diapason.privacy."+c+".machine", report.SevProblem, "diapason.f.machine."+c)
		case strings.EqualFold(p.User, "Deny"):
			f.Add("diapason.privacy."+c+".user", report.SevProblem, "diapason.f.user."+c)
		case strings.EqualFold(p.Desktop, "Deny"):
			f.Add("diapason.privacy."+c+".desktop", report.SevProblem, "diapason.f.desktop."+c)
		}
		var denied []string
		for _, a := range p.Apps {
			if strings.EqualFold(a.Allowed, "Deny") && a.Packaged && isVisio(a.App) {
				denied = append(denied, a.App)
			}
		}
		if len(denied) > 0 {
			x := f.Add("diapason.privacy."+c+".app", report.SevWarning, "diapason.f.appdeny."+c, strings.Join(denied, ", "))
			x.Subject = strings.Join(denied, ", ")
		}
		for _, a := range p.Apps {
			if a.InUse {
				sev := report.SevInfo
				if c == "webcam" {
					sev = report.SevWarning // une caméra n'est utilisable que par une application
				}
				x := f.Add("diapason."+c+".inuse", sev, "diapason.f.inuse."+c, appName(a.App))
				x.Subject = a.App
			}
		}
	}
}

func isVisio(app string) bool {
	a := strings.ToLower(app)
	for _, k := range []string{"teams", "zoom", "webex", "skype", "camera", "windowscamera"} {
		if strings.Contains(a, k) {
			return true
		}
	}
	return false
}

func appName(p string) string {
	if i := strings.LastIndexAny(p, `\/`); i >= 0 {
		return p[i+1:]
	}
	return p
}

func services(f *kit.Finder, s *collect.State) {
	for _, sv := range s.Services {
		critical := sv.Name == "Audiosrv" || sv.Name == "AudioEndpointBuilder"
		switch {
		case sv.Start == 4:
			sev := report.SevWarning
			if critical {
				sev = report.SevCritical
			}
			x := f.Add("diapason.service.disabled", sev, "diapason.f.svc.disabled", sv.Name)
			x.Subject = sv.Name
		case sv.Running != nil && !*sv.Running && critical:
			x := f.Add("diapason.service.stopped", report.SevProblem, "diapason.f.svc.stopped", sv.Name)
			x.Subject = sv.Name
		}
	}
}

func apps(f *kit.Finder, s *collect.State) {
	for _, a := range s.Apps {
		if a.Installed && a.CacheSize >= CacheBig {
			x := f.Add("diapason.cache.big", report.SevInfo, "diapason.f.cache.big", a.Name, kit.Human(a.CacheSize))
			x.Subject = a.CacheDir
		}
	}
}

func manual(f *kit.Finder, m Manual) {
	for _, t := range []struct{ id, v string }{{"mic", m.Mic}, {"camera", m.Camera}, {"speaker", m.Speaker}} {
		switch t.v {
		case "ko":
			f.Add("diapason.manual."+t.id, report.SevProblem, "diapason.f.manual."+t.id+".ko")
		case "ok":
			f.Add("diapason.manual."+t.id, report.SevOK, "diapason.f.manual."+t.id+".ok")
		}
	}
}
