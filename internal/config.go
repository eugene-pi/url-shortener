package internal

import "time"

type Config struct {
	Env         string `yaml:"env"`
	StoragePath string `yaml:"storage_path"`	
	HTTPServer  struct {
		Address     string        `yaml:"address"`
		Timeout     time.Duration `yaml:"timeout"`
		IdleTimeout time.Duration `yaml:"idle_timeout"`
	} `yaml:"http_server"`
}
