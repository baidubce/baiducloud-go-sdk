package cfc

type FlowListItem struct {
	CreatedTime      *string `json:"createdTime,omitempty"`
	Definition       *string `json:"definition,omitempty"`
	Description      *string `json:"description,omitempty"`
	LastModifiedTime *string `json:"lastModifiedTime,omitempty"`
	Name             *string `json:"name,omitempty"`
	CfcType          *string `json:"type,omitempty"`
}
