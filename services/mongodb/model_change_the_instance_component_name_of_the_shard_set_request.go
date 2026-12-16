package mongodb

type ChangeTheInstanceComponentNameOfTheShardSetRequest struct {
	DbInstanceId *string `json:"-"`
	NodeId       *string `json:"-"`
	NodeName     *string `json:"nodeName,omitempty"`
}
