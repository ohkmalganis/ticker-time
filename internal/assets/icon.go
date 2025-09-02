// Este archivo embebe el icono de la aplicación y expone funciones para usarlo
// tanto en la ventana principal (Fyne) como en la bandeja del sistema (systray).

package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed icon/app.png
var appIcon []byte

// AppIconResource retorna un recurso de Fyne con el icono de la aplicación
func AppIconResource() fyne.Resource {
	return fyne.NewStaticResource("app.png", appIcon)
}

// AppIconBytes retorna los bytes crudos para systray
func AppIconBytes() []byte {
	return appIcon
}
