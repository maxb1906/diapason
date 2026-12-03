package collect

import (
	"encoding/binary"
	"testing"

	"github.com/maxb1906/socle/v2/winutil"
)

func systime(y, mo, d, h int) []byte {
	b := make([]byte, 16)
	for i, v := range []int{y, mo, 0, d, h, 0, 0, 0} {
		binary.LittleEndian.PutUint16(b[i*2:], uint16(v))
	}
	return b
}

func endpoint(r *winutil.MemRegistry, flow, id, name, dev string, state uint32, extra ...winutil.Value) {
	k := mmdev + `\` + flow + `\` + id
	_ = r.Set(winutil.HKLM, k, winutil.DWORD("DeviceState", state))
	for _, v := range extra {
		if v.Type == winutil.RegBinary {
			_ = r.Set(winutil.HKLM, k, v)
		} else {
			_ = r.Set(winutil.HKLM, k+`\Properties`, v)
		}
	}
	_ = r.Set(winutil.HKLM, k+`\Properties`, winutil.SZ(pkeyName, name))
	_ = r.Set(winutil.HKLM, k+`\Properties`, winutil.SZ(pkeyDevice, dev))
}

func role(n int, b []byte) winutil.Value {
	return winutil.Value{Name: "Role:" + string(rune('0'+n)), Type: winutil.RegBinary, Bin: b}
}

// Fixture : haut-parleurs Realtek, casque BT (A2DP + mains-libres), micro désactivé.
func Fixture() *winutil.MemRegistry {
	r := winutil.NewMemRegistry()
	endpoint(r, "Render", "{0.0.0.00000000}.{aaa}", "Haut-parleurs", "Realtek(R) Audio", 1,
		role(0, systime(2026, 1, 1, 8)), role(2, systime(2026, 1, 1, 8)))
	endpoint(r, "Render", "{0.0.0.00000000}.{bbb}", "Casque", "WH-1000XM4", 1,
		role(0, systime(2026, 11, 2, 9)), winutil.SZ("{x},1", "{1}.BTHENUM\\{0000110b}"))
	endpoint(r, "Capture", "{0.0.1.00000000}.{ccc}", "Casque", "WH-1000XM4 Hands-Free", 1,
		role(0, systime(2026, 11, 2, 9)), role(2, systime(2026, 11, 2, 9)), winutil.SZ("{x},1", "{1}.BTHHFENUM\\BthHFPAudio"))
	endpoint(r, "Capture", "{0.0.1.00000000}.{ddd}", "Microphone", "Realtek(R) Audio", 2)
	c := consent + "webcam"
	_ = r.Set(winutil.HKCU, c, winutil.SZ("Value", "Allow"))
	_ = r.Set(winutil.HKCU, c+`\NonPackaged`, winutil.SZ("Value", "Allow"))
	np := c + `\NonPackaged\C:#Program Files#Zoom#bin#Zoom.exe`
	_ = r.Set(winutil.HKCU, np, winutil.Value{Name: "LastUsedTimeStart", Type: winutil.RegQWORD, Int: 133000000000000000})
	_ = r.Set(winutil.HKCU, np, winutil.Value{Name: "LastUsedTimeStop", Type: winutil.RegQWORD, Int: 0})
	_ = r.Set(winutil.HKCU, c+`\MSTeams_8wekyb3d8bbwe`, winutil.SZ("Value", "Deny"))
	_ = r.Set(winutil.HKCU, consent+`microphone`, winutil.SZ("Value", "Deny"))
	_ = r.Set(winutil.HKLM, `SYSTEM\CurrentControlSet\Services\Audiosrv`, winutil.DWORD("Start", 2))
	return r
}

func TestEndpoints(t *testing.T) {
	eps, err := Endpoints(Fixture())
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 4 || eps[0].Flow != "render" {
		t.Fatalf("%+v", eps)
	}
	var bt, def int
	for _, e := range eps {
		if e.Device == "WH-1000XM4" && (!e.DefaultConsole || e.DefaultComms || !e.Bluetooth || e.HandsFree) {
			t.Errorf("casque : %+v", e)
		}
		if e.Device == "Realtek(R) Audio" && e.Flow == "render" && (!e.DefaultComms || e.DefaultConsole) {
			t.Errorf("haut-parleurs : %+v", e)
		}
		if e.HandsFree {
			bt++
		}
		if e.State == "disabled" {
			def++
		}
	}
	if bt != 1 || def != 1 {
		t.Fatalf("mains-libres %d, désactivés %d", bt, def)
	}
}

func TestPrivacy(t *testing.T) {
	p := ReadPrivacy(Fixture(), "webcam")
	if p.User != "Allow" || len(p.Apps) != 2 {
		t.Fatalf("%+v", p)
	}
	var zoom *AppUse
	for i := range p.Apps {
		if !p.Apps[i].Packaged {
			zoom = &p.Apps[i]
		}
	}
	if zoom == nil || !zoom.InUse || zoom.App != `C:\Program Files\Zoom\bin\Zoom.exe` || zoom.LastUsed.Year() != 2022 {
		t.Fatalf("%+v", zoom)
	}
}
