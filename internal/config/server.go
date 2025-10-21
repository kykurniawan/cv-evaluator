package config

var serverCfg *server

type server struct {
	port string
}

func Server() *server {
	return serverCfg
}

func (s *server) Port() string {
	return s.port
}
