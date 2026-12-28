package cce

type ReporterTypeConfig struct {
	ReporterType   *string `json:"reporterType,omitempty"`
	ReportTypeName *string `json:"reportTypeName,omitempty"`
	UrlPrefix      *string `json:"urlPrefix,omitempty"`
}
