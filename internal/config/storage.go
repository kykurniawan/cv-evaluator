package config

var storageCfg *storage

type storage struct {
	localStorageBaseDir string
}

func Storage() *storage {
	return storageCfg
}

func (d *storage) LocalStorageBaseDir() string {
	return d.localStorageBaseDir
}
