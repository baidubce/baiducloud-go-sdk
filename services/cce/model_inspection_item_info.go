package cce

type InspectionItemInfo struct {
	ItemNameZH     *string `json:"itemNameZH,omitempty"`
	ItemId         *int32  `json:"itemId,omitempty"`
	Result         *string `json:"result,omitempty"`
	Effect         *string `json:"effect,omitempty"`
	Suggestion     *string `json:"suggestion,omitempty"`
	Grade          *string `json:"grade,omitempty"`
	ComposedResult *string `json:"composedResult,omitempty"`
}
