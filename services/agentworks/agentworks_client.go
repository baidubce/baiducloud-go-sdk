package agentworks

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/textproto"
	"strings"

	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
)

const ()

// CancelTurn
//
// PARAMS:
//   - request: the arguments to CancelTurn
//
// RETURNS:
//   - CancelTurnResponse: The return type of the CancelTurn interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CancelTurn(request *CancelTurnRequest) (*CancelTurnResponse, error) {
	result := &CancelTurnResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCancelTurnUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CheckModelConnectivity
//
// PARAMS:
//   - request: the arguments to CheckModelConnectivity
//
// RETURNS:
//   - CheckModelConnectivityResponse: The return type of the CheckModelConnectivity interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CheckModelConnectivity(request *CheckModelConnectivityRequest) (*CheckModelConnectivityResponse, error) {
	result := &CheckModelConnectivityResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCheckModelConnectivityUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAgent
//
// PARAMS:
//   - request: the arguments to CreateAgent
//
// RETURNS:
//   - CreateAgentResponse: The return type of the CreateAgent interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAgent(request *CreateAgentRequest) (*CreateAgentResponse, error) {
	result := &CreateAgentResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAgentUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateMcp
//
// PARAMS:
//   - request: the arguments to CreateMcp
//
// RETURNS:
//   - CreateMcpResponse: The return type of the CreateMcp interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateMcp(request *CreateMcpRequest) (*CreateMcpResponse, error) {
	result := &CreateMcpResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateMcpUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateModelService
//
// PARAMS:
//   - request: the arguments to CreateModelService
//
// RETURNS:
//   - CreateModelServiceResponse: The return type of the CreateModelService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateModelService(request *CreateModelServiceRequest) (*CreateModelServiceResponse, error) {
	result := &CreateModelServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateModelServiceUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateSession
//
// PARAMS:
//   - request: the arguments to CreateSession
//
// RETURNS:
//   - CreateSessionResponse: The return type of the CreateSession interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateSession(request *CreateSessionRequest) (*CreateSessionResponse, error) {
	result := &CreateSessionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateSessionUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAgent
//
// PARAMS:
//   - request: the arguments to DeleteAgent
//
// RETURNS:
//   - DeleteAgentResponse: The return type of the DeleteAgent interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteAgent(request *DeleteAgentRequest) (*DeleteAgentResponse, error) {
	result := &DeleteAgentResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteAgentUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteConversation
//
// PARAMS:
//   - request: the arguments to DeleteConversation
//
// RETURNS:
//   - DeleteConversationResponse: The return type of the DeleteConversation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteConversation(request *DeleteConversationRequest) (*DeleteConversationResponse, error) {
	result := &DeleteConversationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteConversationUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteFile
//
// PARAMS:
//   - request: the arguments to DeleteFile
//
// RETURNS:
//   - DeleteFileResponse: The return type of the DeleteFile interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteFile(request *DeleteFileRequest) (*DeleteFileResponse, error) {
	result := &DeleteFileResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteFileUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteMcp
//
// PARAMS:
//   - request: the arguments to DeleteMcp
//
// RETURNS:
//   - DeleteMcpResponse: The return type of the DeleteMcp interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteMcp(request *DeleteMcpRequest) (*DeleteMcpResponse, error) {
	result := &DeleteMcpResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteMcpUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteModelService
//
// PARAMS:
//   - request: the arguments to DeleteModelService
//
// RETURNS:
//   - DeleteModelServiceResponse: The return type of the DeleteModelService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteModelService(request *DeleteModelServiceRequest) (*DeleteModelServiceResponse, error) {
	result := &DeleteModelServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDeleteModelServiceUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DownloadFile
//
// PARAMS:
//   - request: the arguments to DownloadFile
//
// RETURNS:
//   - *bce.StreamResponse: 文件二进制流，调用方负责 Close
//   - error: nil if success otherwise the specific error
func (c *Client) DownloadFile(request *DownloadFileRequest) (*bce.StreamResponse, error) {
	result := &bce.StreamResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDownloadFileUri()).
		WithBody(request).
		WithStreamResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryASingleChatRecord
//
// PARAMS:
//   - request: the arguments to QueryASingleChatRecord
//
// RETURNS:
//   - QueryASingleChatRecordResponse: The return type of the QueryASingleChatRecord interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryASingleChatRecord(request *QueryASingleChatRecordRequest) (*QueryASingleChatRecordResponse, error) {
	result := &QueryASingleChatRecordResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryASingleChatRecordUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryASingleSession
//
// PARAMS:
//   - request: the arguments to QueryASingleSession
//
// RETURNS:
//   - QueryASingleSessionResponse: The return type of the QueryASingleSession interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryASingleSession(request *QueryASingleSessionRequest) (*QueryASingleSessionResponse, error) {
	result := &QueryASingleSessionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryASingleSessionUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryAgentDetails
//
// PARAMS:
//   - request: the arguments to QueryAgentDetails
//
// RETURNS:
//   - QueryAgentDetailsResponse: The return type of the QueryAgentDetails interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryAgentDetails(request *QueryAgentDetailsRequest) (*QueryAgentDetailsResponse, error) {
	result := &QueryAgentDetailsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryAgentDetailsUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryAgentList
//
// PARAMS:
//   - request: the arguments to QueryAgentList
//
// RETURNS:
//   - QueryAgentListResponse: The return type of the QueryAgentList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryAgentList(request *QueryAgentListRequest) (*QueryAgentListResponse, error) {
	result := &QueryAgentListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryAgentListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryChatHistoryList
//
// PARAMS:
//   - request: the arguments to QueryChatHistoryList
//
// RETURNS:
//   - QueryChatHistoryListResponse: The return type of the QueryChatHistoryList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryChatHistoryList(request *QueryChatHistoryListRequest) (*QueryChatHistoryListResponse, error) {
	result := &QueryChatHistoryListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryChatHistoryListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryFileList
//
// PARAMS:
//   - request: the arguments to QueryFileList
//
// RETURNS:
//   - QueryFileListResponse: The return type of the QueryFileList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryFileList(request *QueryFileListRequest) (*QueryFileListResponse, error) {
	result := &QueryFileListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryFileListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryMcpDetails
//
// PARAMS:
//   - request: the arguments to QueryMcpDetails
//
// RETURNS:
//   - QueryMcpDetailsResponse: The return type of the QueryMcpDetails interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryMcpDetails(request *QueryMcpDetailsRequest) (*QueryMcpDetailsResponse, error) {
	result := &QueryMcpDetailsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryMcpDetailsUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryMcpList
//
// PARAMS:
//   - request: the arguments to QueryMcpList
//
// RETURNS:
//   - QueryMcpListResponse: The return type of the QueryMcpList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryMcpList(request *QueryMcpListRequest) (*QueryMcpListResponse, error) {
	result := &QueryMcpListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryMcpListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryMcpToolList
//
// PARAMS:
//   - request: the arguments to QueryMcpToolList
//
// RETURNS:
//   - QueryMcpToolListResponse: The return type of the QueryMcpToolList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryMcpToolList(request *QueryMcpToolListRequest) (*QueryMcpToolListResponse, error) {
	result := &QueryMcpToolListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryMcpToolListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryModelList
//
// PARAMS:
//   - request: the arguments to QueryModelList
//
// RETURNS:
//   - QueryModelListResponse: The return type of the QueryModelList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryModelList(request *QueryModelListRequest) (*QueryModelListResponse, error) {
	result := &QueryModelListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQueryModelListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QuerySessionList
//
// PARAMS:
//   - request: the arguments to QuerySessionList
//
// RETURNS:
//   - QuerySessionListResponse: The return type of the QuerySessionList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QuerySessionList(request *QuerySessionListRequest) (*QuerySessionListResponse, error) {
	result := &QuerySessionListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getQuerySessionListUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SubscribeSessionEvents
//
// PARAMS:
//   - request: the arguments to SubscribeSessionEvents
//
// RETURNS:
//   - SubscribeSessionEventsResponse: The return type of the SubscribeSessionEvents interface.
//   - error: nil if success otherwise the specific error
//
// # SubscribeSessionEvents
//
// PARAMS:
//   - request: the arguments to SubscribeSessionEvents
//
// RETURNS:
//   - *bce.StreamResponse: SSE 事件流（text/event-stream），调用方负责 Close
//   - error: nil if success otherwise the specific error
func (c *Client) SubscribeSessionEvents(request *SubscribeSessionEventsRequest) (*bce.StreamResponse, error) {
	result := &bce.StreamResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getSubscribeSessionEventsUri()).
		WithHeader("Accept", "text/event-stream").
		WithBody(request).
		WithStreamResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// SynchronizeMessageSending
//
// PARAMS:
//   - request: the arguments to SynchronizeMessageSending
//
// RETURNS:
//   - SynchronizeMessageSendingResponse: The return type of the SynchronizeMessageSending interface.
//   - error: nil if success otherwise the specific error
func (c *Client) SynchronizeMessageSending(request *SynchronizeMessageSendingRequest) (*SynchronizeMessageSendingResponse, error) {
	result := &SynchronizeMessageSendingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getSynchronizeMessageSendingUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAgent
//
// PARAMS:
//   - request: the arguments to UpdateAgent
//
// RETURNS:
//   - UpdateAgentResponse: The return type of the UpdateAgent interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateAgent(request *UpdateAgentRequest) (*UpdateAgentResponse, error) {
	result := &UpdateAgentResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateAgentUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateMcp
//
// PARAMS:
//   - request: the arguments to UpdateMcp
//
// RETURNS:
//   - UpdateMcpResponse: The return type of the UpdateMcp interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateMcp(request *UpdateMcpRequest) (*UpdateMcpResponse, error) {
	result := &UpdateMcpResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateMcpUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateModelService
//
// PARAMS:
//   - request: the arguments to UpdateModelService
//
// RETURNS:
//   - UpdateModelServiceResponse: The return type of the UpdateModelService interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateModelService(request *UpdateModelServiceRequest) (*UpdateModelServiceResponse, error) {
	result := &UpdateModelServiceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUpdateModelServiceUri()).
		WithBody(request).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UploadFile
//
// PARAMS:
//   - request: the arguments to UploadFile
//
// RETURNS:
//   - UploadFileResponse: The return type of the UploadFile interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UploadFile(request *UploadFileRequest) (*UploadFileResponse, error) {
	result := &UploadFileResponse{}
	if request == nil || request.File == nil {
		return nil, bce.NewBceClientError("UploadFileRequest.File must not be nil")
	}
	body, contentType, err := buildUploadMultipart(request)
	if err != nil {
		return nil, err
	}
	err = bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getUploadFileUri()).
		WithHeader("Content-Type", contentType).
		WithBodyReader(bytes.NewReader(body)).
		WithResult(wrapResult(result)).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// buildUploadMultipart 把文件编码成服务端要求的 multipart/form-data 请求体：
// 第一个 part 字段名固定为 file，文件名取 FileName（缺省 "file"）。
func buildUploadMultipart(request *UploadFileRequest) ([]byte, string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	fileName := "file"
	if request.FileName != nil && *request.FileName != "" {
		fileName = *request.FileName
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="`+escapeFileName(fileName)+`"`)
	header.Set("Content-Type", "application/octet-stream")
	part, err := writer.CreatePart(header)
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(part, request.File); err != nil {
		return nil, "", err
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

func escapeFileName(name string) string {
	name = strings.ReplaceAll(name, "\\", "\\\\")
	name = strings.ReplaceAll(name, `"`, `\"`)
	name = strings.ReplaceAll(name, "\r", "")
	return strings.ReplaceAll(name, "\n", "")
}
