package nds

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "nds." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_ANALYSIS_PATH = "analysisPath"

	CONSTANT_REPORT = "report"

	CONSTANT_TRAFFIC = "traffic"

	CONSTANT_MIRROR = "mirror"

	CONSTANT_RULE_GROUP = "ruleGroup"

	CONSTANT_V1 = "v1"

	CONSTANT_DIAGNOSIS = "diagnosis"

	CONSTANT_RULE = "rule"

	CONSTANT_SESSION = "session"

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
func getCreateMirrorSessionUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_SESSION
}
func getCreateRuleUri(version string, TrafficMirrorRuleGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + TrafficMirrorRuleGroupId + bce.URI_PREFIX + CONSTANT_RULE
}
func getCreateRuleGroupUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_RULE_GROUP
}
func getDeleteAnalysisPathUri(version string, PathId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + PathId
}
func getDeleteAnalysisReportUri(version string, ReportId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + CONSTANT_REPORT + bce.URI_PREFIX + ReportId
}
func getDeleteRuleUri(version string, TrafficMirrorRuleId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_RULE + bce.URI_PREFIX + TrafficMirrorRuleId
}
func getDeleteRuleGroupUri(version string, TrafficMirrorRuleGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_RULE_GROUP + bce.URI_PREFIX + TrafficMirrorRuleGroupId
}
func getDeleteTrafficImageSessionUri(version string, TrafficMirrorSessionId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_SESSION + bce.URI_PREFIX + TrafficMirrorSessionId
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
func getListMirrorSessionsUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_SESSION
}
func getListRuleGroupsUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_RULE_GROUP
}
func getStartAnalysisUri(version string, PathId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ANALYSIS_PATH + bce.URI_PREFIX + PathId + bce.URI_PREFIX + CONSTANT_ANALYSE
}
func getStartMirrorSessionUri(version string, TrafficMirrorSessionId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_SESSION + bce.URI_PREFIX + TrafficMirrorSessionId
}
func getStopMirrorSessionUri(version string, TrafficMirrorSessionId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_SESSION + bce.URI_PREFIX + TrafficMirrorSessionId
}
func getUpdateRuleUri(version string, TrafficMirrorRuleId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_RULE + bce.URI_PREFIX + TrafficMirrorRuleId
}
func getUpdateRuleGroupUri(version string, TrafficMirrorRuleGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_RULE_GROUP + bce.URI_PREFIX + TrafficMirrorRuleGroupId
}
func getUpdateTrafficImageSessionUri(version string, TrafficMirrorSessionId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_TRAFFIC + bce.URI_PREFIX + CONSTANT_MIRROR + bce.URI_PREFIX + CONSTANT_SESSION + bce.URI_PREFIX + TrafficMirrorSessionId
}
