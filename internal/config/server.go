package config

var serverCfg *ServerConfig

type ServerConfig struct {
	port         string
	authUser     string
	authPassword string
}

func Server() *ServerConfig {
	return serverCfg
}

func (s *ServerConfig) Port() string {
	return s.port
}

func (s *ServerConfig) AuthUser() string {
	return s.authUser
}

func (s *ServerConfig) AuthPassword() string {
	return s.authPassword
}
