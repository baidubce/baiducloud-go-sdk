package apm

type ExperimentComparison struct {
	DatasetRecord     *ExperimentDatasetRecord `json:"datasetRecord,omitempty"`
	ExperimentResults []*ComparedExperimentRun `json:"experimentResults,omitempty"`
}
