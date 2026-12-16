package mongodb

type RestartMultipleInstancesRequest struct {
	DbInstanceIds []*string `json:"-"`
}
