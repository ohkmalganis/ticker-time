// Este archivo implementa el temporizador con goroutines, cuenta regresiva
// reversible y un callback para ejecutar el beep cuando el temporizador expira.

package timer

import (
	"context"
	"sync"
	"time"
)

// Callback al expirar el intervalo
type OnTick func()

// Timer administra el intervalo, el conteo restante y el ciclo de ejecución
type Timer struct {
	// Mutex para proteger el acceso concurrente
	mu sync.Mutex

	// Duración configurada
	interval time.Duration

	// Contexto para cancelación
	ctx    context.Context
	cancel context.CancelFunc

	// Callback que se dispara al finalizar cada intervalo
	onTick OnTick

	// Canal interno para notificar cambios del tiempo restante
	remainingCh chan time.Duration

	// Indica si está corriendo
	running bool
}

// NewTimer crea una instancia del temporizador
func NewTimer(d time.Duration, cb OnTick) *Timer {
	return &Timer{
		interval:    d,
		onTick:      cb,
		remainingCh: make(chan time.Duration, 1),
	}
}

// Start inicia el ciclo del temporizador
func (t *Timer) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return
	}

	t.ctx, t.cancel = context.WithCancel(context.Background())
	t.running = true

	go t.loop(t.ctx)
}

// Stop detiene el temporizador
func (t *Timer) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return
	}

	t.cancel()
	t.running = false
}

// SetInterval actualiza la duración del intervalo
func (t *Timer) SetInterval(d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.interval = d
}

// RemainingChannel expone el canal con el tiempo restante
func (t *Timer) RemainingChannel() <-chan time.Duration {
	return t.remainingCh
}

// loop ejecuta la cuenta atrás y dispara el callback
func (t *Timer) loop(ctx context.Context) {
	// Reiniciamos el ciclo con la duración configurada
	remaining := t.interval
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			remaining -= 200 * time.Millisecond
			if remaining < 0 {
				// Notificamos fin y ejecutamos callback
				t.onTick()
				// Reiniciamos el ciclo
				remaining = t.interval
			}
			// Publicamos el tiempo restante sin bloquear
			select {
			case t.remainingCh <- remaining:
			default:
			}
		}
	}
}
