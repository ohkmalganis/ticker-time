// Comentario: Bandeja del sistema. Se ejecuta en una goroutine distinta al main.

package tray

import (
	_ "image/png"
	"log"

	"github.com/getlantern/systray"

	"github.com/ohkmalganis/ticker-time/internal/assets"
	"github.com/ohkmalganis/ticker-time/internal/config"
	"github.com/ohkmalganis/ticker-time/internal/timer"
	"github.com/ohkmalganis/ticker-time/internal/ui"
)

type OpenConfigFunc func()

type ConfigState struct{ val config.AppConfig }

func NewConfigState(init config.AppConfig) *ConfigState { return &ConfigState{val: init} }
func (s *ConfigState) Get() config.AppConfig            { return s.val }
func (s *ConfigState) Set(c config.AppConfig)           { s.val = c }
func (s *ConfigState) GetIntervalMinutes() int          { return s.val.IntervalMinutes }
func (s *ConfigState) GetVolume() int                   { return s.val.Volume }
func (s *ConfigState) GetSoundFile() string             { return s.val.SoundFile }

func Run(_ OpenConfigFunc) error {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	state := NewConfigState(cfg)
	sched := timer.New(state)

	onReady := func() {
		if len(assets.Icon) > 0 {
			systray.SetIcon(assets.Icon)
		}
		systray.SetTitle("Ticker time")
		systray.SetTooltip("Timer en segundo plano")

		log.Println("[tray] systray onReady")

		mOpen := systray.AddMenuItem("Abrir configuración", "Mostrar ventana")
		mStart := systray.AddMenuItem("Iniciar", "Iniciar timer")
		mPause := systray.AddMenuItem("Pausar", "Pausar timer")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Salir", "Cerrar aplicación")

		go func() {
			for {
				select {
				case <-mOpen.ClickedCh:
					ui.RequestOpen(func(c config.AppConfig) { state.Set(c) })
				case <-mStart.ClickedCh:
					log.Println("[tray] start clicked")
					sched.Start()
				case <-mPause.ClickedCh:
					log.Println("[tray] pause clicked")
					sched.Stop()
				case <-mQuit.ClickedCh:
					log.Println("[tray] quit clicked")
					sched.Stop()
					systray.Quit()
					return
				}
			}
		}()
	}
	onExit := func() {
		log.Println("[tray] systray onExit")
	}

	systray.Run(onReady, onExit)
	return nil
}
