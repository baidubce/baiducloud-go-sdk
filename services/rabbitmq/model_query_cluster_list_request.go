package rabbitmq

type QueryClusterListRequest struct {
	Marker          *string `json:"-"`
	MaxKeys         *int32  `json:"-"`
	ClusterName     *string `json:"-"`
	State           *string `json:"-"`
	Mode            *string `json:"-"`
	RabbitmqVersion *string `json:"-"`
	Payment         *string `json:"-"`
	TagKey          *string `json:"-"`
	TagValue        *string `json:"-"`
}
