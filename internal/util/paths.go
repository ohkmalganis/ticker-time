// internal/util/paths.go

package util

import (
	"os"
	"path/filepath"
	"runtime"
)

// Retorna el directorio de configuración del usuario para esta app.
func UserConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		// Fallback mínimo por si el sistema no lo define.
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", herr
		}
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "AppData", "Roaming", "pomodoro-beep"), nil
		}
		return filepath.Join(home, ".config", "pomodoro-beep"), nil
	}
	return filepath.Join(base, "pomodoro-beep"), nil
}

// Retorna la ruta absoluta a la carpeta de sonidos dentro del proyecto en ejecución.
func SoundsDir() string {
	return filepath.Join("assets", "sounds")
}
