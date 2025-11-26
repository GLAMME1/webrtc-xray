package domain

type XRayWebRTCOptions struct {
	SDP         string   `json:"sdp"`
	ICEUfrag    string   `json:"ice_ufrag"`
	ICEPwd      string   `json:"ice_pwd"`
	Candidates  []string `json:"candidates"`
	TURNUrls    []string `json:"turn_urls"`
	TURNUser    string   `json:"turn_user"`
	TURNPass    string   `json:"turn_pass"`
	Fingerprint string   `json:"fingerprint"`
	DTLS        bool     `json:"dtls"`
}

type XRayConfig struct {
	Protocol  string            `json:"protocol"`
	Transport string            `json:"transport"`
	Settings  XRayWebRTCOptions `json:"settings"`
}

type XRayConfigBuilder interface {
	BuildConfig(sdp, ufrag, pwd, fingerprint string, cands []string, turnUrls []string, turnUser, turnPass string, dtls bool) XRayConfig
}
