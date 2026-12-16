package mongodb

type BackupModel struct {
	BackupDescription *string `json:"backupDescription,omitempty"`
	BackupEndTime     *string `json:"backupEndTime,omitempty"`
	BackupId          *string `json:"backupId,omitempty"`
	BackupMethod      *string `json:"backupMethod,omitempty"`
	BackupMode        *string `json:"backupMode,omitempty"`
	BackupSize        *int32  `json:"backupSize,omitempty"`
	BackupStartTime   *string `json:"backupStartTime,omitempty"`
	BackupStatus      *string `json:"backupStatus,omitempty"`
	BackupType        *string `json:"backupType,omitempty"`
}
