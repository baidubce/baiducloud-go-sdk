package mongodb

type RestartTheShardInstanceComponentRequest struct {
	DbInstanceId *string `json:"-"`
	NodeId       *string `json:"-"`
}
