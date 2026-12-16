package mongodb

type CreateWhitelistGroupingRequest struct {
	InstanceId *string   `json:"-"`
	Name       *string   `json:"name,omitempty"`
	Ips        []*string `json:"ips,omitempty"`
}
