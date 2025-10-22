package config

var databaseCfg *DatabaseConfig

type DatabaseConfig struct {
	dsn string
}

func Database() *DatabaseConfig {
	return databaseCfg
}

func (d *DatabaseConfig) DSN() string {
	return d.dsn
}