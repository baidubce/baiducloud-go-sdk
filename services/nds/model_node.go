package nds

type Node struct {
	Id           *string `json:"id,omitempty"`
	ResourceType *string `json:"resourceType,omitempty"`
	NodeStatus   *string `json:"nodeStatus,omitempty"`
	Data         *string `json:"data,omitempty"`
}
