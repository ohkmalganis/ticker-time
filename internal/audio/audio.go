// Este archivo encapsula la reproducción de audio MP3 usando go-mp3 y oto/v2.
// Comentario: En oto/v2 el Context no expone Close(); cerramos el Player y dejamos el GC manejar el contexto.
// Comentario: Agregamos una pequeña espera para no hacer busy-wait en el ciclo de reproducción.

package audio

import (
	"io"
	"time"

	"github.com/hajimehoshi/go-mp3"
	"github.com/hajimehoshi/oto/v2"
)

// ReproduceMP3 recibe un lector seekable de MP3 y reproduce bloqueando hasta terminar.
func ReproduceMP3(r io.ReadSeeker) error {
	// Decodificamos el mp3
	decoder, err := mp3.NewDecoder(r)
	if err != nil {
		return err
	}

	// Creamos el contexto de audio con parámetros estándar
	// Comentario: 2 canales, 2 bytes por muestra (16-bit).
	ctx, ready, err := oto.NewContext(decoder.SampleRate(), 2, 2)
	if err != nil {
		return err
	}
	<-ready

	// Creamos el reproductor usando el decoder como fuente
	player := ctx.NewPlayer(decoder)
	defer func() {
		_ = player.Close()
	}()

	// Iniciamos reproducción
	player.Play()

	// Esperamos a que termine sin consumir CPU en bucle activo
	for player.IsPlaying() {
		time.Sleep(10 * time.Millisecond)
	}

	// Retornamos nil si todo salió bien
	return nil
}
