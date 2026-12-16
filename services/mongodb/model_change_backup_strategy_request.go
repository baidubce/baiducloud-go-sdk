package mongodb

type ChangeBackupStrategyRequest struct {
	DbInstanceId              *string `json:"-"`
	AutoBackupEnable          *string `json:"autoBackupEnable,omitempty"`
	PreferredBackupPeriod     *string `json:"preferredBackupPeriod,omitempty"`
	PreferredBackupTime       *string `json:"preferredBackupTime,omitempty"`
	BackupMethod              *string `json:"backupMethod,omitempty"`
	EnableIncrementBackup     *int32  `json:"enableIncrementBackup,omitempty"`
	BackupRetentionPeriod     *int32  `json:"backupRetentionPeriod,omitempty"`
	IncrBackupRetentionPeriod *int32  `json:"incrBackupRetentionPeriod,omitempty"`
}
