package apm

type DatasourceView struct {
	ApmType  *string       `json:"type,omitempty"`
	LogStore *LogStoreView `json:"logStore,omitempty"`
	Fields   []*TraceField `json:"fields,omitempty"`
}
