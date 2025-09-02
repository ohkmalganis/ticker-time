// Comentario: Lazo que dispara el sonido alineado al reloj del sistema.

package timer

import (
	"path/filepath"
	"time"

	"github.com/ohkmalganis/ticker-time/internal/audio"
	"github.com/ohkmalganis/ticker-time/internal/util"
)

type ConfigProvider interface {
	GetIntervalMinutes() int
	GetVolume() int
	GetSoundFile() string
}

type Scheduler struct {
	stop   chan struct{}
	player *audio.Player
	cfg    ConfigProvider
}

func New(cfg ConfigProvider) *Scheduler {
	return &Scheduler{
		stop:   make(chan struct{}),
		player: audio.New(),
		cfg:    cfg,
	}
}

func (s *Scheduler) Start() { go s.loop() }

func (s *Scheduler) Stop() { close(s.stop) }

func (s *Scheduler) loop() {
	for {
		interval := s.cfg.GetIntervalMinutes()
		if interval <= 0 {
			interval = 1
		}
		now := time.Now()
		next := nextAligned(now, time.Duration(interval)*time.Minute)

		select {
		case <-time.After(time.Until(next)):
			s.player.SetVolume(s.cfg.GetVolume())
			soundPath := filepath.Join(util.SoundsDir(), s.cfg.GetSoundFile())
			_ = s.player.PlayFile(soundPath) // manejar error si quieres notificar
		case <-s.stop:
			return
		}
	}
}

func nextAligned(t time.Time, step time.Duration) time.Time {
	trunc := t.Truncate(step)
	if trunc.Equal(t) {
		return t.Add(step)
	}
	return trunc.Add(step)
}
