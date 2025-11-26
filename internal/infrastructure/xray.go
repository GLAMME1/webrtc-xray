package infrastructure

import "webrtc-xray/internal/domain"

type VLESSWebRTCXRayBuilder struct{}

func NewVLESSWebRTCXRayBuilder() domain.XRayConfigBuilder {
	return &VLESSWebRTCXRayBuilder{}
}

func (b *VLESSWebRTCXRayBuilder) BuildConfig(sdp, ufrag, pwd, fingerprint string, cands, turnUrls []string, turnUser, turnPass string, dtls bool) domain.XRayConfig {
	return domain.XRayConfig{
		Protocol:  "vless",
		Transport: "webrtc",
		Settings: domain.XRayWebRTCOptions{
			SDP:         sdp,
			ICEUfrag:    ufrag,
			ICEPwd:      pwd,
			Candidates:  cands,
			TURNUrls:    turnUrls,
			TURNUser:    turnUser,
			TURNPass:    turnPass,
			Fingerprint: fingerprint,
			DTLS:        dtls,
		},
	}
}
