package server

import "log"

type Config struct {
	Host   string
	Port   int
	Logger *log.Logger
}

func NewServer(cfg *Config) {
	// TODO : implement server
}
