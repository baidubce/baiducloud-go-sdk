package rds

type AddAccountApiAtTableGranularityRequest struct {
	InstanceId    *string                     `json:"-"`
	User          *string                     `json:"user,omitempty"`
	Host          *string                     `json:"host,omitempty"`
	Password      *string                     `json:"password,omitempty"`
	RdsType       *string                     `json:"type,omitempty"`
	SuperUserFlag *string                     `json:"superUserFlag,omitempty"`
	Remark        *string                     `json:"remark,omitempty"`
	Privilege     *TableLevelPrivilegeRequest `json:"privilege,omitempty"`
}
