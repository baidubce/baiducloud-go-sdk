package mongodb

type RestoreTheDatabaseTableToANewInstanceRequest struct {
	SrcDbInstanceId    *string             `json:"srcDbInstanceId,omitempty"`
	SrcRegion          *string             `json:"srcRegion,omitempty"`
	RestoreTime        *string             `json:"restoreTime,omitempty"`
	BackupId           *string             `json:"backupId,omitempty"`
	TableRestore       *bool               `json:"tableRestore,omitempty"`
	TableRestoreParams []*TableRestoreItem `json:"tableRestoreParams,omitempty"`
}
