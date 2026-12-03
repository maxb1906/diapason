//go:build !windows

package collect

import (
	"errors"

	"github.com/maxb1906/socle/v2/winutil"
)

type otherSys struct{}

// NewSystem renvoie l'accès système (hors Windows : vide).
func NewSystem() System { return otherSys{} }

func (otherSys) PnP() ([]PnPDevice, error)           { return nil, winutil.ErrNotWindows }
func (otherSys) ServiceRunning(string) (bool, error) { return false, errors.New("windows only") }
func (otherSys) AppDirs() map[string][]string        { return map[string][]string{} }
