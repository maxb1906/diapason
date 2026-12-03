// Package diapason est l'outil de diagnostic audio et visio de la suite
// Casse (cadrage docs/cadrages/diapason.md) : périphériques audio, caméras,
// confidentialité, Bluetooth, services et applications de visio. Lecture
// seule.
package diapason

import (
	"embed"
	"encoding/json"
	"io/fs"
	"strconv"
	"strings"
	"time"

	"github.com/maxb1906/diapason/internal/analyze"
	"github.com/maxb1906/diapason/internal/collect"
	"github.com/maxb1906/diapason/internal/kit"
	_ "github.com/maxb1906/diapason/internal/loc" // catalogues
	"github.com/maxb1906/socle/v2/app"
	"github.com/maxb1906/socle/v2/report"
	"github.com/maxb1906/socle/v2/suite"
	"github.com/maxb1906/socle/v2/winutil"
)

//go:embed frontend
var frontend embed.FS

// Sources permet aux tests de remplacer le registre et le système.
var Sources = func() (winutil.Registry, collect.System) {
	return winutil.SystemRegistry(), collect.NewSystem()
}

// Tool renvoie la définition de Diapason.
func Tool() *app.Tool {
	fe, _ := fs.Sub(frontend, "frontend")
	return &app.Tool{ID: "diapason", Suite: "casse", TitleKey: "diapason.title", Assets: fe, Width: 1180, Height: 800,
		Commands: []app.Command{
			{Name: "check", Summary: "diapason.cmd.check", Run: func(c *app.Context, args []string) (*report.Report, error) {
				if len(args) > 0 {
					return nil, app.Usagef("check: argument inattendu %q", args[0])
				}
				return Check(c, analyze.Manual{}), nil
			}},
		},
		Methods: map[string]app.Method{
			"check": func(c *app.Context, a json.RawMessage) (any, error) {
				var m analyze.Manual
				if err := app.Decode(a, &m); err != nil {
					return nil, err
				}
				r := Check(c, m)
				c.FinishReport(r)
				return r, nil
			},
		},
		Contract: &app.Contract{Domain: "audio-visio", Scope: suite.ScopeMachine, Profiles: []app.Profile{{
			Profile: suite.Profile{ID: "bilan",
				Label: suite.T3("Audio, caméra et visio", "Audio, camera en videobellen", "Audio, camera and video calls"),
				Admin: suite.AdminNo, DurationS: 15,
				Footprint: suite.T3("Lecture seule (registre, WMI, état des services, taille des caches de visio).", "Alleen lezen (register, WMI, status van services, grootte van videobelcaches).", "Read-only (registry, WMI, service state, video-call cache sizes).")},
			Run: func(c *app.Context, _ *suite.Request) (*report.Report, error) { return Check(c, analyze.Manual{}), nil },
		}}},
	}
}

// Check produit le rapport complet.
func Check(c *app.Context, m analyze.Manual) *report.Report {
	reg, sys := Sources()
	s := collect.Collect(reg, sys, 5*time.Second)
	r := c.NewReport("diapason.report.check")
	for _, f := range analyze.Analyze(c.L, s, m) {
		r.Add(f)
	}
	sections(c, r, s)
	for k, e := range s.Errors {
		r.AddLimit(c.T("diapason.limit.collect", k, e))
	}
	r.AddLimit(c.T("diapason.limit.default"))
	r.AddLimit(c.T("diapason.limit.inuse"))
	if m.Mic == "" && m.Camera == "" && m.Speaker == "" {
		r.AddLimit(c.T("diapason.limit.manual"))
	}
	_ = r.SetData(s)
	return r
}

func sections(c *app.Context, r *report.Report, s *collect.State) {
	et := report.Table{Columns: []string{c.T("diapason.c.flow"), c.T("diapason.c.name"), c.T("diapason.c.device"), c.T("diapason.c.state"), c.T("diapason.c.default")}}
	for _, e := range s.Endpoints {
		var d []string
		if e.DefaultConsole {
			d = append(d, c.T("diapason.default.console"))
		}
		if e.DefaultComms {
			d = append(d, c.T("diapason.default.comms"))
		}
		name := e.Name
		if e.Bluetooth {
			name += " (Bluetooth)"
		}
		et.Rows = append(et.Rows, []string{c.T("diapason.flow." + e.Flow), name, e.Device, c.T("diapason.state." + e.State), strings.Join(d, ", ")})
	}
	r.AddSection(report.Section{ID: "endpoints", Title: c.T("diapason.s.endpoints"), Tables: []report.Table{et}})
	dt := report.Table{Columns: []string{c.T("diapason.c.name"), c.T("diapason.c.class"), c.T("diapason.c.code")}}
	for _, d := range s.Devices {
		dt.Rows = append(dt.Rows, []string{d.Name, d.Class, strconv.Itoa(d.ErrorCode)})
	}
	r.AddSection(report.Section{ID: "devices", Title: c.T("diapason.s.devices"), Tables: []report.Table{dt}})
	pt := report.Table{Columns: []string{c.T("diapason.c.capability"), c.T("diapason.c.machine"), c.T("diapason.c.user"), c.T("diapason.c.desktop"), c.T("diapason.c.policy")}}
	at := report.Table{Columns: []string{c.T("diapason.c.capability"), c.T("diapason.c.app"), c.T("diapason.c.state"), c.T("diapason.c.lastused")}}
	for _, p := range s.Privacy {
		pt.Rows = append(pt.Rows, []string{p.Capability, p.Machine, p.User, p.Desktop, strconv.Itoa(p.Policy)})
		for i, a := range p.Apps {
			if i >= 15 {
				break
			}
			st := a.Allowed
			if a.InUse {
				st += " — " + c.T("diapason.inuse")
			}
			last := ""
			if !a.LastUsed.IsZero() {
				last = a.LastUsed.Local().Format("2006-01-02 15:04")
			}
			at.Rows = append(at.Rows, []string{p.Capability, a.App, st, last})
		}
	}
	r.AddSection(report.Section{ID: "privacy", Title: c.T("diapason.s.privacy"), Tables: []report.Table{pt, at}})
	st := report.Table{Columns: []string{"Service", c.T("diapason.c.start"), c.T("diapason.c.running")}}
	for _, sv := range s.Services {
		run := ""
		if sv.Running != nil {
			run = strconv.FormatBool(*sv.Running)
		}
		st.Rows = append(st.Rows, []string{sv.Name, strconv.Itoa(sv.Start), run})
	}
	r.AddSection(report.Section{ID: "services", Title: c.T("diapason.s.services"), Tables: []report.Table{st}})
	apt := report.Table{Columns: []string{c.T("diapason.c.app"), c.T("diapason.c.cache")}}
	for _, a := range s.Apps {
		if a.Installed {
			apt.Rows = append(apt.Rows, []string{a.Name, kit.Human(a.CacheSize) + " — " + a.CacheDir})
		}
	}
	r.AddSection(report.Section{ID: "apps", Title: c.T("diapason.s.apps"), Tables: []report.Table{apt}})
}
