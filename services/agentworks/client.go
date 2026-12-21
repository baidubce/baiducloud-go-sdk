package agentworks

import (
	"strings"

	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	// DEFAULT_ENDPOINT 是 AgentWorks 服务域名（控制面与运行时共用）。
	DEFAULT_ENDPOINT = "aw-harness." + bce.DEFAULT_REGION + ".baidubce.com"

	// HeaderActorId 是企业后端代员工操作的操作者标识请求头。
	HeaderActorId = "X-Agentworks-Actor-Id"

	CONSTANT_V1 = "v1"

	CONSTANT_AGENTS = "agents"

	CONSTANT_MCPS = "mcps"

	CONSTANT_UPDATE = "update"

	CONSTANT_SESSIONS = "sessions"

	CONSTANT_TURN = "turn"

	CONSTANT_CANCEL = "cancel"

	CONSTANT_MESSAGES = "messages"

	CONSTANT_GET = "get"

	CONSTANT_CHECK_MODEL_CONNECTIVITY = "checkModelConnectivity"

	CONSTANT_LIST = "list"

	CONSTANT_CREATE = "create"

	CONSTANT_EVENTS = "events"

	CONSTANT_DELETE_MODEL_SERVICE = "deleteModelService"

	CONSTANT_MESSAGE = "message"

	CONSTANT_CREATE_MODEL_SERVICE = "createModelService"

	CONSTANT_FILES = "files"

	CONSTANT_DELETE = "delete"

	CONSTANT_UPLOAD = "upload"

	CONSTANT_DOWNLOAD = "download"

	CONSTANT_UPDATE_MODEL_SERVICE = "updateModelService"

	CONSTANT_TOOLS = "tools"

	CONSTANT_MODELS = "models"
)

// Client of agentworks service is a kind of BceClient, so derived from BceClient
type Client struct {
	*bce.BceClient
	// actorId 非空时，除 adminOnlyPaths 里的企业共享资产管理接口外，其余请求都带
	// X-Agentworks-Actor-Id，表示代该员工操作。
	actorId string
}

// SetActorId 设置代操作员工标识，返回自身以支持链式调用。传空串表示以管理员身份调用。
func (c *Client) SetActorId(actorId string) *Client {
	c.actorId = actorId
	return c
}

// ActorId 返回当前设置的代操作员工标识。
func (c *Client) ActorId() string {
	return c.actorId
}

// adminOnlyPaths 是仅管理员可调用、SDK 不发送 X-Agentworks-Actor-Id 的接口。
// 服务端把这些接口放在 RequireAdmin 之后：请求一旦带 X-Agentworks-Actor-Id 就被判成员工身份，
// 直接返回 403。
var adminOnlyPaths = map[string]struct{}{
	getCreateAgentUri():            {},
	getUpdateAgentUri():            {},
	getDeleteAgentUri():            {},
	getCreateModelServiceUri():     {},
	getUpdateModelServiceUri():     {},
	getDeleteModelServiceUri():     {},
	getCheckModelConnectivityUri(): {},
	getCreateMcpUri():              {},
	getUpdateMcpUri():              {},
	getDeleteMcpUri():              {},
	getQueryMcpToolListUri():       {},
}

// SendRequest 覆盖底层发送，按 actorId 给请求注入 X-Agentworks-Actor-Id。
func (c *Client) SendRequest(req *bce.BceRequest, resp *bce.BceResponse) error {
	if c.actorId != "" {
		path := req.Uri()
		if i := strings.IndexByte(path, '?'); i >= 0 {
			path = path[:i]
		}
		if _, ok := adminOnlyPaths[path]; !ok {
			req.SetHeader(HeaderActorId, c.actorId)
		}
	}
	return c.BceClient.SendRequest(req, resp)
}

func NewClient(ak, sk, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{BceClient: client}, nil
}

func NewClientWithApiKey(apiKey, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithApiKey(apiKey, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{BceClient: client}, nil
}

func NewClientWithAccessToken(apiKey, secretKey, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAccessToken(apiKey, secretKey, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{BceClient: client}, nil
}

func getCancelTurnUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_TURN + bce.URI_PREFIX + CONSTANT_CANCEL
}
func getCheckModelConnectivityUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_CHECK_MODEL_CONNECTIVITY
}
func getCreateAgentUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_CREATE
}
func getCreateMcpUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MCPS + bce.URI_PREFIX + CONSTANT_CREATE
}
func getCreateModelServiceUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_CREATE_MODEL_SERVICE
}
func getCreateSessionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS
}
func getDeleteAgentUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_DELETE
}
func getDeleteConversationUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_DELETE
}
func getDeleteFileUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_FILES + bce.URI_PREFIX + CONSTANT_DELETE
}
func getDeleteMcpUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MCPS + bce.URI_PREFIX + CONSTANT_DELETE
}
func getDeleteModelServiceUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_DELETE_MODEL_SERVICE
}
func getDownloadFileUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_FILES + bce.URI_PREFIX + CONSTANT_DOWNLOAD
}
func getQueryASingleChatRecordUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_MESSAGES + bce.URI_PREFIX + CONSTANT_GET
}
func getQueryASingleSessionUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_GET
}
func getQueryAgentDetailsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_GET
}
func getQueryAgentListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryChatHistoryListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_MESSAGES + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryFileListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_FILES + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryMcpDetailsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MCPS + bce.URI_PREFIX + CONSTANT_GET
}
func getQueryMcpListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MCPS + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryMcpToolListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MCPS + bce.URI_PREFIX + CONSTANT_TOOLS + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryModelListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MODELS + bce.URI_PREFIX + CONSTANT_LIST
}
func getQuerySessionListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_LIST
}
func getSubscribeSessionEventsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_EVENTS
}
func getSynchronizeMessageSendingUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_SESSIONS + bce.URI_PREFIX + CONSTANT_MESSAGE
}
func getUpdateAgentUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_UPDATE
}
func getUpdateMcpUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_MCPS + bce.URI_PREFIX + CONSTANT_UPDATE
}
func getUpdateModelServiceUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_UPDATE_MODEL_SERVICE
}
func getUploadFileUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_AGENTS + bce.URI_PREFIX + CONSTANT_FILES + bce.URI_PREFIX + CONSTANT_UPLOAD
}
