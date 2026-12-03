// Commande diapason : diagnostic audio et visio (suite Casse).
package main

import (
	"github.com/maxb1906/diapason"
	"github.com/maxb1906/socle/v2/app"
	_ "github.com/maxb1906/socle/v2/app/wailsgui"
)

func main() { app.Main(diapason.Tool()) }
