package config

var storageCfg *StorageConfig

type StorageConfig struct {
	localStorageBaseDir string
}

func Storage() *StorageConfig {
	return storageCfg
}

func (d *StorageConfig) LocalStorageBaseDir() string {
	return d.localStorageBaseDir
}
