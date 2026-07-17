package api

import (
	"fmt"
)

type Config struct {
	Host string `env:"MIME_API_HOST, default=0.0.0.0"`
	Port uint16 `env:"MIME_API_PORT, default=8080"`
}

func (c *Config) GetHost() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
