// Comentario: Reproductor MP3 con control de volumen usando faiface/beep.
// Comentario: Usa effects.Volume para manejar dB a partir de porcentaje.

package audio

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/effects"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

type Player struct {
	mu         sync.Mutex
	volume     int             // 0..100
	sampleRate beep.SampleRate // p.ej. 44100
}

func New() *Player {
	p := &Player{volume: 80, sampleRate: 44100}
	_ = speaker.Init(p.sampleRate, p.sampleRate.N(time.Second/10))
	return p
}

func (p *Player) SetVolume(percent int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	p.volume = percent
}

func (p *Player) PlayFile(path string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return err
	}
	defer f.Close()

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		return err
	}
	defer streamer.Close()

	if format.SampleRate != p.sampleRate {
		p.sampleRate = format.SampleRate
		speaker.Close()
		if err := speaker.Init(p.sampleRate, p.sampleRate.N(time.Second/10)); err != nil {
			return err
		}
	}

	ctrl := &beep.Ctrl{Streamer: streamer, Paused: false}
	amp := &effects.Volume{
		Streamer: ctrl,
		Base:     2,
		Volume:   volumeToDB(p.volume), // dB
		Silent:   false,
	}

	done := make(chan struct{})
	speaker.Play(beep.Seq(amp, beep.Callback(func() { close(done) })))
	<-done
	return nil
}

// Comentario: Mapea porcentaje lineal 0..100 → dB aproximados para un control agradable.
func volumeToDB(percent int) float64 {
	if percent <= 0 {
		return -60
	}
	if percent >= 100 {
		return 0
	}
	return -20.0 * (1 - float64(percent)/100.0)
}
