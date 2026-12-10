package nds

type ListHistoryDiagnosisRequest struct {
	ResourceInstanceId *string `json:"-"`
	Marker             *string `json:"-"`
	MaxKeys            *int32  `json:"-"`
}
