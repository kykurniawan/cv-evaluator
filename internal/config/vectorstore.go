package config

type vectorstore struct {
	qdrantHost string
	qdrantPort int
}

var vectorstoreCfg *vectorstore

func Vectorstore() *vectorstore {
	return vectorstoreCfg
}

func (v *vectorstore) QdrantHost() string {
	return v.qdrantHost
}

func (v *vectorstore) QdrantPort() int {
	return v.qdrantPort
}