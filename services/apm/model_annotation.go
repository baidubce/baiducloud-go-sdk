package apm

type Annotation struct {
	StartTime      *string             `json:"startTime,omitempty"`
	EndTime        *string             `json:"endTime,omitempty"`
	Scores         []*AnnotationAnswer `json:"scores,omitempty"`
	Annotator      *string             `json:"annotator,omitempty"`
	AnnotatorName  *string             `json:"annotatorName,omitempty"`
	AnnotationTime *string             `json:"annotationTime,omitempty"`
}
