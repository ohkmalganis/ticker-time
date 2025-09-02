// internal/config/config.go

package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ohkmalganis/ticker-time/internal/util"
)

// Estructura persistida de configuración de la app.
type AppConfig struct {
	// Intervalo en minutos. Debe ser uno de [1,5,10,30,60].
	IntervalMinutes int `json:"interval_minutes"`

	// Volumen de 0 a 100 (porcentaje).
	Volume int `json:"volume"`

	// Nombre de archivo MP3 a reproducir (relativo a assets/sounds).
	SoundFile string `json:"sound_file"`
}

// Retorna una configuración por defecto.
func Default() AppConfig {
	return AppConfig{
		IntervalMinutes: 25,
		Volume:          80,
		SoundFile:       "beep-1s.mp3",
	}
}

// Carga la configuración desde el archivo de usuario; si no existe, crea con valores por defecto.
func Load() (AppConfig, error) {
	cfgDir, err := util.UserConfigDir()
	if err != nil {
		return Default(), err
	}
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return Default(), err
	}
	cfgPath := filepath.Join(cfgDir, "config.json")
	f, err := os.Open(cfgPath)
	if os.IsNotExist(err) {
		def := Default()
		_ = Save(def)
		return def, nil
	}
	if err != nil {
		return Default(), err
	}
	defer f.Close()

	var c AppConfig
	if err := json.NewDecoder(f).Decode(&c); err != nil {
		return Default(), err
	}
	return c, nil
}

// Guarda la configuración actual en disco.
func Save(c AppConfig) error {
	cfgDir, err := util.UserConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return err
	}
	cfgPath := filepath.Join(cfgDir, "config.json")
	tmp := cfgPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(c); err != nil {
		return err
	}
	return os.Rename(tmp, cfgPath)
}
