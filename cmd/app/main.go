// Este archivo inicia la aplicación Fyne, muestra la ventana de configuración
// al inicio, y registra el menú de la bandeja del sistema para correr en segundo plano.

package main

import (
	"fyne.io/fyne/v2/app"
	"github.com/ohkmalganis/ticker-time/internal/ui"
)

func main() {
	// Creamos la app Fyne
	a := app.New()

	// Creamos la UI principal que incluye la ventana de configuración y el menú de la bandeja
	ui.InitAndRun(a)
}
