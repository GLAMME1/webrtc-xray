package domain

type CallRequest struct {
	Provider string   `json:"provider" binding:"required"`
	Accounts []string `json:"accounts" binding:"required,len=2"`
}

type WebRTCInfo struct {
	SDP           string   `json:"sdp"`
	ICECandidates []string `json:"ice_candidates"`
}

type XRayConfig struct {
	Protocol  string      `json:"protocol"`
	Transport string      `json:"transport"`
	Settings  interface{} `json:"settings"`
}

type FullCallResponse struct {
	A struct {
		WebRTC   WebRTCInfo   `json:"webrtc"`
		XRayConf XRayConfig   `json:"xray_conf"`
	} `json:"a"`
	B struct {
		WebRTC   WebRTCInfo   `json:"webrtc"`
		XRayConf XRayConfig   `json:"xray_conf"`
	} `json:"b"`
}

// Бизнес-интерфейс для сервиса звонков
// Конкретная реализация будет в app/service.go

//go:generate mockgen -destination=../mocks/CallService.go -package=mocks webrtc-xray/internal/domain CallService

type CallService interface {
	CreateCall(req CallRequest) (FullCallResponse, error)
}
