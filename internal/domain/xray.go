package domain

type XRayConfig struct {
	Protocol  string                 `json:"protocol"`
	Transport string                 `json:"transport"`
	Settings  map[string]interface{} `json:"settings"`
}

type XRayConfigBuilder interface {
	BuildConfig(sdp string, ice []string) XRayConfig
}
