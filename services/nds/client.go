package nds

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "nds." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_ANALYSIS_PATH = "analysisPath"

	CONSTANT_REPORT = "report"

	CONSTANT_V1 = "v1"

	CONSTANT_DIAGNOSIS = "diagnosis"

	CONSTANT_RESOURCE_INSTANCE = "resourceInstance"

	CONSTANT_HISTORY_DIAGNOSIS = "historyDiagnosis"

	CONSTANT_ANALYSE = "analyse"
)

// Client of nds service is a kind of BceClient, so derived from BceClient
type Client struct {
	*bce.BceClient
}

func NewClient(ak, sk, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func getCreateAnalysisPathUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH
}
func getCreateDiagnoseUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_DIAGNOSIS
}
func getDeleteAnalysisPathUri(version string, PathId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + PathId
}
func getDeleteAnalysisReportUri(version string, ReportId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + CONSTANT_REPORT + bce.URI_PREFIX + ReportId
}
func getGetAnalysisReportUri(version string, ReportId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + CONSTANT_REPORT + bce.URI_PREFIX + ReportId
}
func getGetDiagnosisDetailUri(DiagnosisInstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_DIAGNOSIS + bce.URI_PREFIX + DiagnosisInstanceId
}
func getListDiagnosisUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_DIAGNOSIS
}
func getListHistoryDiagnosisUri(ResourceInstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_DIAGNOSIS + bce.URI_PREFIX + CONSTANT_RESOURCE_INSTANCE + bce.URI_PREFIX + ResourceInstanceId + bce.URI_PREFIX + CONSTANT_HISTORY_DIAGNOSIS
}
func getStartAnalysisUri(version string, PathId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + PathId + bce.URI_PREFIX + CONSTANT_ANALYSE
}
