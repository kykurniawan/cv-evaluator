package config

var serverCfg *server

type server struct {
	port         string
	authUser     string
	authPassword string
}

func Server() *server {
	return serverCfg
}

func (s *server) Port() string {
	return s.port
}

func (s *server) AuthUser() string {
	return s.authUser
}

func (s *server) AuthPassword() string {
	return s.authPassword
}
