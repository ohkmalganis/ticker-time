// Este archivo embebe el sonido por defecto y expone un lector que soporta Seek y Close.
// Comentario: io.NopCloser envuelve en ReadCloser, pero no implementa Seek.
// Comentario: Creamos un tipo que combina *bytes.Reader con un Close no-op para cumplir io.ReadSeekCloser.

package assets

import (
	"bytes"
	_ "embed"
	"io"
)

//go:embed sounds/beep-1.mp3
var beep1s []byte

// readSeekNopCloser implementa io.ReadSeekCloser sobre *bytes.Reader con Close no-op
type readSeekNopCloser struct {
	*bytes.Reader
}

// Close implementa un cierre sin operación para cumplir la interfaz
func (readSeekNopCloser) Close() error { return nil }

// DefaultBeep retorna un lector seekable y cerrable del beep por defecto
func DefaultBeep() io.ReadSeekCloser {
	return readSeekNopCloser{bytes.NewReader(beep1s)}
}
