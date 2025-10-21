package config

var databaseCfg *database

type database struct {
	dsn string
}

func Database() *database {
	return databaseCfg
}

func (d *database) DSN() string {
	return d.dsn
}