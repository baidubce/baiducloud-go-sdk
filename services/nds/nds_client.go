package nds

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const (
	VERSION_V1 = "v1"
)

// CreateAnalysisPath
//
// PARAMS:
//   - request: the arguments to CreateAnalysisPath
//
// RETURNS:
//   - CreateAnalysisPathResponse: The return type of the CreateAnalysisPath interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAnalysisPath(request *CreateAnalysisPathRequest) (*CreateAnalysisPathResponse, error) {
	result := &CreateAnalysisPathResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAnalysisPathUri(VERSION_V1)).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateDiagnose
//
// PARAMS:
//   - request: the arguments to CreateDiagnose
//
// RETURNS:
//   - CreateDiagnoseResponse: The return type of the CreateDiagnose interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateDiagnose(request *CreateDiagnoseRequest) (*CreateDiagnoseResponse, error) {
	result := &CreateDiagnoseResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateDiagnoseUri()).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateMirrorSession
//
// PARAMS:
//   - request: the arguments to CreateMirrorSession
//
// RETURNS:
//   - CreateMirrorSessionResponse: The return type of the CreateMirrorSession interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateMirrorSession(request *CreateMirrorSessionRequest) (*CreateMirrorSessionResponse, error) {
	result := &CreateMirrorSessionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateMirrorSessionUri(VERSION_V1)).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateRule
//
// PARAMS:
//   - request: the arguments to CreateRule
//
// RETURNS:
//   - CreateRuleResponse: The return type of the CreateRule interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateRule(request *CreateRuleRequest) (*CreateRuleResponse, error) {
	result := &CreateRuleResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateRuleUri(VERSION_V1, util.StringValue(request.TrafficMirrorRuleGroupId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateRuleGroup
//
// PARAMS:
//   - request: the arguments to CreateRuleGroup
//
// RETURNS:
//   - CreateRuleGroupResponse: The return type of the CreateRuleGroup interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateRuleGroup(request *CreateRuleGroupRequest) (*CreateRuleGroupResponse, error) {
	result := &CreateRuleGroupResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateRuleGroupUri(VERSION_V1)).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAnalysisPath
//
// PARAMS:
//   - request: the arguments to DeleteAnalysisPath
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteAnalysisPath(request *DeleteAnalysisPathRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteAnalysisPathUri(VERSION_V1, util.StringValue(request.PathId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		Do()
}

// DeleteAnalysisReport
//
// PARAMS:
//   - request: the arguments to DeleteAnalysisReport
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteAnalysisReport(request *DeleteAnalysisReportRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteAnalysisReportUri(VERSION_V1, util.StringValue(request.ReportId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		Do()
}

// DeleteRule
//
// PARAMS:
//   - request: the arguments to DeleteRule
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteRule(request *DeleteRuleRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteRuleUri(VERSION_V1, util.StringValue(request.TrafficMirrorRuleId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		Do()
}

// DeleteRuleGroup
//
// PARAMS:
//   - request: the arguments to DeleteRuleGroup
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteRuleGroup(request *DeleteRuleGroupRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteRuleGroupUri(VERSION_V1, util.StringValue(request.TrafficMirrorRuleGroupId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		Do()
}

// DeleteTrafficImageSession
//
// PARAMS:
//   - request: the arguments to DeleteTrafficImageSession
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteTrafficImageSession(request *DeleteTrafficImageSessionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteTrafficImageSessionUri(VERSION_V1, util.StringValue(request.TrafficMirrorSessionId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		Do()
}

// GetAnalysisReport
//
// PARAMS:
//   - request: the arguments to GetAnalysisReport
//
// RETURNS:
//   - GetAnalysisReportResponse: The return type of the GetAnalysisReport interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetAnalysisReport(request *GetAnalysisReportRequest) (*GetAnalysisReportResponse, error) {
	result := &GetAnalysisReportResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetAnalysisReportUri(VERSION_V1, util.StringValue(request.ReportId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetDiagnosisDetail
//
// PARAMS:
//   - request: the arguments to GetDiagnosisDetail
//
// RETURNS:
//   - GetDiagnosisDetailResponse: The return type of the GetDiagnosisDetail interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetDiagnosisDetail(request *GetDiagnosisDetailRequest) (*GetDiagnosisDetailResponse, error) {
	result := &GetDiagnosisDetailResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetDiagnosisDetailUri(util.StringValue(request.DiagnosisInstanceId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListDiagnosis
//
// PARAMS:
//   - request: the arguments to ListDiagnosis
//
// RETURNS:
//   - ListDiagnosisResponse: The return type of the ListDiagnosis interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListDiagnosis(request *ListDiagnosisRequest) (*ListDiagnosisResponse, error) {
	result := &ListDiagnosisResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListDiagnosisUri()).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithQueryParamFilter("resourceType", util.StringValue(request.ResourceType)).
		WithQueryParamFilter("diagnosisInstanceStatus", util.StringValue(request.DiagnosisInstanceStatus)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListHistoryDiagnosis
//
// PARAMS:
//   - request: the arguments to ListHistoryDiagnosis
//
// RETURNS:
//   - ListHistoryDiagnosisResponse: The return type of the ListHistoryDiagnosis interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListHistoryDiagnosis(request *ListHistoryDiagnosisRequest) (*ListHistoryDiagnosisResponse, error) {
	result := &ListHistoryDiagnosisResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListHistoryDiagnosisUri(util.StringValue(request.ResourceInstanceId))).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListMirrorSessions
//
// PARAMS:
//   - request: the arguments to ListMirrorSessions
//
// RETURNS:
//   - ListMirrorSessionsResponse: The return type of the ListMirrorSessions interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListMirrorSessions(request *ListMirrorSessionsRequest) (*ListMirrorSessionsResponse, error) {
	result := &ListMirrorSessionsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListMirrorSessionsUri(VERSION_V1)).
		WithQueryParamFilter("sourceType", util.StringValue(request.SourceType)).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListRuleGroups
//
// PARAMS:
//   - request: the arguments to ListRuleGroups
//
// RETURNS:
//   - ListRuleGroupsResponse: The return type of the ListRuleGroups interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListRuleGroups(request *ListRuleGroupsRequest) (*ListRuleGroupsResponse, error) {
	result := &ListRuleGroupsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getListRuleGroupsUri(VERSION_V1)).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StartAnalysis
//
// PARAMS:
//   - request: the arguments to StartAnalysis
//
// RETURNS:
//   - StartAnalysisResponse: The return type of the StartAnalysis interface.
//   - error: nil if success otherwise the specific error
func (c *Client) StartAnalysis(request *StartAnalysisRequest) (*StartAnalysisResponse, error) {
	result := &StartAnalysisResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getStartAnalysisUri(VERSION_V1, util.StringValue(request.PathId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// StartMirrorSession
//
// PARAMS:
//   - request: the arguments to StartMirrorSession
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) StartMirrorSession(request *StartMirrorSessionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getStartMirrorSessionUri(VERSION_V1, util.StringValue(request.TrafficMirrorSessionId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		Do()
}

// StopMirrorSession
//
// PARAMS:
//   - request: the arguments to StopMirrorSession
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) StopMirrorSession(request *StopMirrorSessionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getStopMirrorSessionUri(VERSION_V1, util.StringValue(request.TrafficMirrorSessionId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		Do()
}

// UpdateRule
//
// PARAMS:
//   - request: the arguments to UpdateRule
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateRule(request *UpdateRuleRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateRuleUri(VERSION_V1, util.StringValue(request.TrafficMirrorRuleId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// UpdateRuleGroup
//
// PARAMS:
//   - request: the arguments to UpdateRuleGroup
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateRuleGroup(request *UpdateRuleGroupRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateRuleGroupUri(VERSION_V1, util.StringValue(request.TrafficMirrorRuleGroupId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// UpdateTrafficImageSession
//
// PARAMS:
//   - request: the arguments to UpdateTrafficImageSession
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateTrafficImageSession(request *UpdateTrafficImageSessionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateTrafficImageSessionUri(VERSION_V1, util.StringValue(request.TrafficMirrorSessionId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}
