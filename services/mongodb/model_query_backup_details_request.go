package mongodb

type QueryBackupDetailsRequest struct {
	DbInstanceId *string `json:"-"`
	BackupId     *string `json:"-"`
}
