package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryBackupStrategyResponse struct {
	bce.BaseResponse
	AutoBackupEnable          *string `json:"autoBackupEnable,omitempty"`
	PreferredBackupPeriod     *string `json:"preferredBackupPeriod,omitempty"`
	PreferredBackupTime       *string `json:"preferredBackupTime,omitempty"`
	BackupRetentionPeriod     *int32  `json:"backupRetentionPeriod,omitempty"`
	EnableIncrementBackup     *int32  `json:"enableIncrementBackup,omitempty"`
	BackupMethod              *string `json:"backupMethod,omitempty"`
	IncrBackupRetentionPeriod *int32  `json:"incrBackupRetentionPeriod,omitempty"`
}
