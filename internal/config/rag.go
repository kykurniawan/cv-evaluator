package config

type RAGConfig struct {
	groundTruthDir        string
	caseStudyFile         string
	cvRubricFile          string
	projectRubricFile     string
	jobDescSubdir         string
	chunkSize             int
	chunkOverlap          int
	searchLimitJobDesc    int
	searchLimitCVRubric   int
	searchLimitCaseStudy  int
	searchLimitProjRubric int
	snippetWordLimit      int
}

var ragCfg *RAGConfig

func RAG() *RAGConfig {
	return ragCfg
}

func (r *RAGConfig) GroundTruthDir() string {
	return r.groundTruthDir
}

func (r *RAGConfig) CaseStudyFile() string {
	return r.caseStudyFile
}

func (r *RAGConfig) CVRubricFile() string {
	return r.cvRubricFile
}

func (r *RAGConfig) ProjectRubricFile() string {
	return r.projectRubricFile
}

func (r *RAGConfig) JobDescSubdir() string {
	return r.jobDescSubdir
}

func (r *RAGConfig) ChunkSize() int {
	return r.chunkSize
}

func (r *RAGConfig) ChunkOverlap() int {
	return r.chunkOverlap
}

func (r *RAGConfig) SearchLimitJobDesc() int {
	return r.searchLimitJobDesc
}

func (r *RAGConfig) SearchLimitCVRubric() int {
	return r.searchLimitCVRubric
}

func (r *RAGConfig) SearchLimitCaseStudy() int {
	return r.searchLimitCaseStudy
}

func (r *RAGConfig) SearchLimitProjRubric() int {
	return r.searchLimitProjRubric
}

func (r *RAGConfig) SnippetWordLimit() int {
	return r.snippetWordLimit
}
