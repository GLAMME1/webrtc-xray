package domain

type WebRTCSession struct {
	SDP           string
	ICECandidates []string
}

type WebRTCBuilder interface {
	CreateSession() (WebRTCSession, error)
}
