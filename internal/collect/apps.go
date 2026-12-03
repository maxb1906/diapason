package collect

import (
	"os"
	"sort"
	"time"

	"github.com/maxb1906/diapason/internal/kit"
)

func collectApps(sys System, max time.Duration) []App {
	dirs := sys.AppDirs()
	names := make([]string, 0, len(dirs))
	for n := range dirs {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []App
	for _, n := range names {
		a := App{Name: n}
		for _, d := range dirs[n] {
			if st, err := os.Stat(d); err == nil && st.IsDir() {
				a.Installed = true
				a.CacheDir = d
				a.CacheSize, _, _ = kit.DirSize(d, 200000, max)
				break
			}
		}
		out = append(out, a)
	}
	return out
}
