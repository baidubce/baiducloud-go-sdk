package mongodb

type MasterSlaveSwitchingOfShardInstanceComponentsRequest struct {
	DbInstanceId *string `json:"-"`
	NodeId       *string `json:"-"`
}
