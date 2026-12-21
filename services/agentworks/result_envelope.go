package agentworks

import "encoding/json"

// resultEnvelope 在模块内解包成功响应的 {"result": <payload>, "requestId": "<id>"} 外壳，
// 避免改动公共 bce 包影响其他产品。
type resultEnvelope struct {
	target interface{}
}

// wrapResult 供 bce.RequestBuilder.WithResult 使用，解码时自动解包 result 外壳。
func wrapResult(target interface{}) interface{} {
	return &resultEnvelope{target: target}
}

// UnmarshalJSON 仅当顶层对象只有 result 或 result+requestId 时解包 result，其余按原样解码。
func (e *resultEnvelope) UnmarshalJSON(data []byte) error {
	var env map[string]json.RawMessage
	if err := json.Unmarshal(data, &env); err == nil && len(env) <= 2 {
		if inner, ok := env["result"]; ok {
			_, hasRequestID := env["requestId"]
			if hasRequestID || len(env) == 1 {
				return json.Unmarshal(inner, e.target)
			}
		}
	}
	return json.Unmarshal(data, e.target)
}

// SetMetaData 转发给被包装的结果对象，保留 bce 包注入响应元数据的行为。
func (e *resultEnvelope) SetMetaData(metadata map[string]string) {
	if receiver, ok := e.target.(interface {
		SetMetaData(map[string]string)
	}); ok {
		receiver.SetMetaData(metadata)
	}
}
