package mongodb

type Member struct {
	MemberId    *string `json:"memberId,omitempty"`
	MongoStatus *string `json:"mongoStatus,omitempty"`
	MongoType   *string `json:"mongoType,omitempty"`
	Readonly    *string `json:"readonly,omitempty"`
	ZoneName    *string `json:"zoneName,omitempty"`
	Ip          *string `json:"ip,omitempty"`
	MongoHost   *string `json:"mongoHost,omitempty"`
}
