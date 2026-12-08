package config

import (
	"log/slog"
	"net"
	"strconv"
)

type Config struct {
	Server ServerConfig
	Logger *slog.Logger
}

type ServerConfig struct {
	Host string
	Port int
}

// SetAddress set the address of the server
func (s ServerConfig) SetAddress() string {
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
}
