package infrastructure

import "webrtc-xray/internal/domain"

type VLESSWebRTCXRayBuilder struct{}

func NewVLESSWebRTCXRayBuilder() domain.XRayConfigBuilder {
	return &VLESSWebRTCXRayBuilder{}
}

func (b *VLESSWebRTCXRayBuilder) BuildConfig(sdp string, ice []string) domain.XRayConfig {
	return domain.XRayConfig{
		Protocol:  "vless",
		Transport: "webrtc",
		Settings: map[string]interface{}{
			"sdp": sdp,
			"ice_candidates": ice,
		},
	}
}
