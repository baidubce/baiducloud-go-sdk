package mongodb

type DbInstanceSimpleModel struct {
	DbInstanceId     *string `json:"dbInstanceId,omitempty"`
	ConnectionString *string `json:"connectionString,omitempty"`
	Port             *string `json:"port,omitempty"`
}
