package mongodb

type DeleteBackupRequest struct {
	DbInstanceId *string `json:"-"`
	BackupId     *string `json:"-"`
}
