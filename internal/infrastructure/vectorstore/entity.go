package vectorstore

type Document struct {
	ID    string
	Text  string
	Type  DocumentType
	Score float32
}
