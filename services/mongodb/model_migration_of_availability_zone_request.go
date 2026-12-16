package mongodb

type MigrationOfAvailabilityZoneRequest struct {
	DbInstanceId *string      `json:"-"`
	Subnets      *SubnetModel `json:"subnets,omitempty"`
	SubnetId     *string      `json:"subnetId,omitempty"`
	ZoneName     *string      `json:"zoneName,omitempty"`
	Members      *MemberMode  `json:"members,omitempty"`
	Role         *string      `json:"role,omitempty"`
}
