package mongodb

type ChangeInstanceNameRequest struct {
	DbInstanceId   *string `json:"-"`
	DbInstanceName *string `json:"dbInstanceName,omitempty"`
}
