// Este archivo centraliza el cambio de tema claro/oscuro usando Fyne.

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// ApplyTheme aplica el tema pedido a la app
func ApplyTheme(a fyne.App, mode string) {
	// Normalizamos el modo a minúsculas
	switch mode {
	case "dark":
		a.Settings().SetTheme(theme.DarkTheme())
	default:
		a.Settings().SetTheme(theme.LightTheme())
	}
}
