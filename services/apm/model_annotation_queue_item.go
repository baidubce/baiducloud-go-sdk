package apm

type AnnotationQueueItem struct {
	ItemId             *string             `json:"itemId,omitempty"`
	ObjectType         *string             `json:"objectType,omitempty"`
	ObjectId           *string             `json:"objectId,omitempty"`
	Input              *interface{}        `json:"input,omitempty"`
	Output             *interface{}        `json:"output,omitempty"`
	Status             *string             `json:"status,omitempty"`
	Scores             []*AnnotationAnswer `json:"scores,omitempty"`
	NormalizedScoreAvg *float64            `json:"normalizedScoreAvg,omitempty"`
	Annotator          *string             `json:"annotator,omitempty"`
	AnnotatorName      *string             `json:"annotatorName,omitempty"`
	AnnotationTime     *string             `json:"annotationTime,omitempty"`
	UpdatedTimestamp   *string             `json:"updatedTimestamp,omitempty"`
	StartTime          *string             `json:"startTime,omitempty"`
	EndTime            *string             `json:"endTime,omitempty"`
}
