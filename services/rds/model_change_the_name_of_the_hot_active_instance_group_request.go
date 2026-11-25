package rds

type ChangeTheNameOfTheHotActiveInstanceGroupRequest struct {
	GroupId *string `json:"-"`
	Name    *string `json:"name,omitempty"`
}
