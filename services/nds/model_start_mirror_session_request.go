package nds

type StartMirrorSessionRequest struct {
	TrafficMirrorSessionId *string `json:"-"`
	ClientToken            *string `json:"-"`
	Action                 *string `json:"-"`
}
