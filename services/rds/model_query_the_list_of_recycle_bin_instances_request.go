package rds

type QueryTheListOfRecycleBinInstancesRequest struct {
	Marker  *string `json:"-"`
	MaxKeys *int32  `json:"-"`
}
