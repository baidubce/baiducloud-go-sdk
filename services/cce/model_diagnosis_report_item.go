package cce

type DiagnosisReportItem struct {
	ItemId         *int32  `json:"itemId,omitempty"`
	Result         *bool   `json:"result,omitempty"`
	ComposedResult *string `json:"composedResult,omitempty"`
	Value          *string `json:"value,omitempty"`
	ExactMessage   *string `json:"exactMessage,omitempty"`
	ItemNameZH     *string `json:"itemNameZH,omitempty"`
	Description    *string `json:"description,omitempty"`
	Suggestion     *string `json:"suggestion,omitempty"`
	Grade          *string `json:"grade,omitempty"`
	Enable         *bool   `json:"enable,omitempty"`
}
