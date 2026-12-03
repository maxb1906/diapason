package analyze

import (
	"testing"

	"github.com/maxb1906/diapason/internal/collect"
	"github.com/maxb1906/socle/v2/i18n"
	"github.com/maxb1906/socle/v2/report"
)

func codes(fs []report.Finding) map[string]report.Severity {
	m := map[string]report.Severity{}
	for _, f := range fs {
		m[f.Code] = f.Severity
		if f.Title == "" || f.Title[:9] == "diapason." {
			panic("titre non traduit : " + f.Code)
		}
	}
	return m
}

func TestAnalyze(t *testing.T) {
	no := false
	s := &collect.State{
		Endpoints: []collect.Endpoint{
			{ID: "a", Flow: "render", Name: "Haut-parleurs", Device: "Realtek", State: "active", DefaultConsole: true},
			{ID: "b", Flow: "render", Name: "Casque", Device: "Jabra", State: "active", DefaultComms: true},
			{ID: "c", Flow: "capture", Name: "Casque", Device: "BT HF", State: "active", HandsFree: true, Bluetooth: true},
			{ID: "d", Flow: "capture", Name: "Micro", Device: "Realtek", State: "disabled"},
		},
		Devices: []collect.PnPDevice{{Name: "Integrated Camera", Class: "Camera", ErrorCode: 28}},
		Privacy: []collect.Privacy{
			{Capability: "webcam", User: "Allow", Desktop: "Deny", Apps: []collect.AppUse{{App: `C:\Zoom\Zoom.exe`, InUse: true}, {App: "MSTeams_8wekyb3d8bbwe", Packaged: true, Allowed: "Deny"}}},
			{Capability: "microphone", Policy: 2},
		},
		Services: []collect.Service{{Name: "Audiosrv", Start: 2, Running: &no}, {Name: "bthserv", Start: 4}},
		Apps:     []collect.App{{Name: "Teams", Installed: true, CacheSize: 2 << 30}},
	}
	m := codes(Analyze(i18n.For("fr"), s, Manual{Mic: "ko", Camera: "ok"}))
	want := map[string]report.Severity{
		"diapason.endpoint.disabled": report.SevInfo, "diapason.bt.handsfree": report.SevWarning,
		"diapason.default.split.render": report.SevInfo, "diapason.device.error": report.SevProblem,
		"diapason.privacy.webcam.desktop": report.SevProblem, "diapason.privacy.webcam.app": report.SevWarning,
		"diapason.webcam.inuse": report.SevWarning, "diapason.privacy.microphone.policy": report.SevProblem,
		"diapason.service.stopped": report.SevProblem, "diapason.service.disabled": report.SevWarning,
		"diapason.cache.big": report.SevInfo, "diapason.manual.mic": report.SevProblem, "diapason.manual.camera": report.SevOK,
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s : %q, attendu %q", k, m[k], v)
		}
	}
	if _, ok := m["diapason.render.none"]; ok {
		t.Error("render.none inattendu")
	}
	if _, ok := m["diapason.camera.none"]; ok {
		t.Error("camera.none inattendu")
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	m := codes(Analyze(i18n.For("nl"), &collect.State{}, Manual{}))
	for _, k := range []string{"diapason.render.none", "diapason.capture.none", "diapason.camera.none"} {
		if _, ok := m[k]; !ok {
			t.Error(k)
		}
	}
	m = codes(Analyze(i18n.For("en"), &collect.State{Errors: map[string]string{"mmdevices": "x", "pnp": "y"}}, Manual{}))
	if len(m) != 1 || m["diapason.ok"] != report.SevOK {
		t.Fatal(m)
	}
}
