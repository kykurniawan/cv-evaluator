package config

type VectorstoreConfig struct {
	qdrantHost     string
	qdrantPort     int
	collectionName string
}

var vectorstoreCfg *VectorstoreConfig

func Vectorstore() *VectorstoreConfig {
	return vectorstoreCfg
}

func (v *VectorstoreConfig) QdrantHost() string {
	return v.qdrantHost
}

func (v *VectorstoreConfig) QdrantPort() int {
	return v.qdrantPort
}

func (v *VectorstoreConfig) CollectionName() string {
	return v.collectionName
}
