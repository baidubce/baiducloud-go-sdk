package apm

type AnnotationAnswer struct {
	ScoreConfigId  *string      `json:"scoreConfigId,omitempty"`
	DataType       *string      `json:"dataType,omitempty"`
	Value          *interface{} `json:"value,omitempty"`
	Reason         *string      `json:"reason,omitempty"`
	Annotator      *string      `json:"annotator,omitempty"`
	AnnotatorName  *string      `json:"annotatorName,omitempty"`
	AnnotationTime *string      `json:"annotationTime,omitempty"`
	QueueId        *string      `json:"queueId,omitempty"`
	QueueName      *string      `json:"queueName,omitempty"`
}
