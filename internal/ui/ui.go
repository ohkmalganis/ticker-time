// Este archivo construye la ventana de configuración, el switch de tema,
// el botón de play, el contador reversible, la vista previa del sonido,
// y gestiona el comportamiento de segundo plano con bandeja del sistema.

package ui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/getlantern/systray"

	"github.com/ohkmalganis/ticker-time/internal/assets"
	"github.com/ohkmalganis/ticker-time/internal/audio"
	"github.com/ohkmalganis/ticker-time/internal/timer"
)

// opciones de minutos válidos
var minuteOptions = []string{"1", "2", "5", "10", "30", "60"}

// InitAndRun crea la UI, registra la bandeja y muestra la ventana de configuración
func InitAndRun(a fyne.App) {
	// Aplicamos tema por defecto claro
	ApplyTheme(a, "light")

	// Creamos la ventana principal de configuración
	w := a.NewWindow("Ticker Time - Settings")

	// Asignamos el icono embebido
	w.SetIcon(assets.AppIconResource())

	// Preparamos estado del temporizador iniciando detenido
	currentInterval := time.Minute
	t := timer.NewTimer(currentInterval, func() {
		// Reproducimos el beep al expirar
		r := assets.DefaultBeep()
		_ = audio.ReproduceMP3(r)
	})

	// Creamos controles UI
	content := buildConfigUI(a, w, t, &currentInterval)

	// Establecemos contenido y tamaño
	w.SetContent(content)
	w.Resize(fyne.NewSize(520, 380))

	// Interceptamos el cierre para enviar a segundo plano
	w.SetCloseIntercept(func() {
		// Ocultamos la ventana en lugar de cerrar
		w.Hide()
	})

	// Registramos la bandeja del sistema con opciones Mostrar y Salir
	setupSystemTray(a, w, t)

	// Mostramos la ventana de configuración al iniciar
	w.ShowAndRun()
}

// buildConfigUI crea el panel de configuración
func buildConfigUI(a fyne.App, w fyne.Window, t *timer.Timer, currentInterval *time.Duration) fyne.CanvasObject {
	// Switch de tema con etiqueta
	themeLabel := widget.NewLabel("Modo de tema")
	themeSwitch := widget.NewCheck("Dark", func(on bool) {
		// Cambiamos el tema según el estado del switch
		if on {
			ApplyTheme(a, "dark")
		} else {
			ApplyTheme(a, "light")
		}
	})
	// Dejamos por defecto apagado para modo claro
	themeSwitch.SetChecked(false)

	// Selector de intervalo en minutos
	intervalLabel := widget.NewLabel("Intervalo (minutos)")
	intervalSelect := widget.NewSelect(minuteOptions, func(v string) {
		// Parseamos el valor en minutos
		d, _ := time.ParseDuration(v + "m")
		*currentInterval = d
		t.SetInterval(d)
	})
	// Valor por defecto de 1 minuto
	intervalSelect.SetSelected("1")

	// Etiqueta de título del contador
	counterTitle := widget.NewLabel("Tiempo restante para el siguiente beep")

	// Contador grande y verde con canvas.Text
	counterText := canvasCounter()

	// Botón Play para iniciar el temporizador
	playBtn := widget.NewButtonWithIcon("Iniciar", theme.MediaPlayIcon(), func() {
		// Iniciamos el temporizador si no está corriendo
		t.Start()
	})

	// Botón Stop para detener el temporizador
	stopBtn := widget.NewButtonWithIcon("Detener", theme.MediaPauseIcon(), func() {
		// Detenemos el temporizador
		t.Stop()
	})

	// Botón para probar el sonido
	testSoundBtn := widget.NewButton("Probar sonido", func() {
		// Reproducimos el sonido embebido a modo de vista previa
		r := assets.DefaultBeep()
		_ = audio.ReproduceMP3(r)
	})

	// Suscribimos el contador al canal del temporizador
	go func() {
		for remaining := range t.RemainingChannel() {
			// Actualizamos el texto del contador en formato mm:ss
			updateCanvasCounter(counterText, remaining)
			// Solicitamos refresco de la ventana
			w.Canvas().Refresh(counterText)
		}
	}()

	// Contenedor principal con layout vertical
	form := container.NewVBox(
		themeLabel,
		themeSwitch,
		intervalLabel,
		intervalSelect,
		counterTitle,
		counterText,
		container.NewHBox(playBtn, stopBtn, testSoundBtn),
	)

	// Retornamos el contenido
	return container.NewPadded(form)
}

// setupSystemTray crea el menú de la bandeja del sistema y su comportamiento usando systray
func setupSystemTray(a fyne.App, w fyne.Window, t *timer.Timer) {
	// Ejecutamos la bandeja del sistema en un goroutine
	go systray.Run(func() {
		// Comentario: Configuramos título e ítems del menú. El ícono es opcional.
		systray.SetTitle(" Ticker Time")
		systray.SetIcon(assets.AppIconBytes())

		// Comentario: Item para mostrar la configuración
		showItem := systray.AddMenuItem("Show config", "")

		// Comentario: Separador opcional para claridad
		systray.AddSeparator()

		// Comentario: Item para salir de la app
		exitItem := systray.AddMenuItem("[X] Close", "")

		// Comentario: Manejamos clicks en un loop
		go func() {
			for {
				select {
				case <-showItem.ClickedCh:
					// Comentario: Mostramos la ventana. Si estaba oculta, se trae al frente.
					w.Show()
					w.RequestFocus()
				case <-exitItem.ClickedCh:
					// Comentario: Detenemos el timer y salimos de systray y la app
					t.Stop()
					systray.Quit()
					a.Quit()
					return
				}
			}
		}()
	}, func() {
		// Comentario: onExit de la systray, no es necesario lógica extra aquí.
	})
}

// canvasCounter crea el texto de contador verde con tamaño 24 usando canvas.Text
func canvasCounter() *canvas.Text {
	// Comentario: Color verde intenso, tamaño 24, centrado
	txt := canvas.NewText("00:00", color.NRGBA{R: 0, G: 128, B: 0, A: 255})
	txt.TextSize = 24
	txt.Alignment = fyne.TextAlignCenter
	return txt
}

// updateCanvasCounter actualiza el contenido del contador a mm:ss
func updateCanvasCounter(txt *canvas.Text, d time.Duration) {
	// Comentario: Normalizamos valores negativos a cero
	if d < 0 {
		d = 0
	}
	// Comentario: Calculamos minutos y segundos
	total := int(d.Seconds())
	min := total / 60
	sec := total % 60

	// Comentario: Formateamos el valor y refrescamos
	txt.Text = fmt.Sprintf("%02d:%02d", min, sec)
	canvas.Refresh(txt)
}
