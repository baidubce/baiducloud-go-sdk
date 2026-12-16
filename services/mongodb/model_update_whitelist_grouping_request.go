package mongodb

type UpdateWhitelistGroupingRequest struct {
	InstanceId *string   `json:"-"`
	Uuid       *string   `json:"-"`
	Name       *string   `json:"name,omitempty"`
	Ips        []*string `json:"ips,omitempty"`
}
