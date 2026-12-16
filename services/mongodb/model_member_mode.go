package mongodb

type MemberMode struct {
	SubnetId *string `json:"subnetId,omitempty"`
	Role     *string `json:"role,omitempty"`
}
