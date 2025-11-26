package infrastructure

import (
	"github.com/pion/webrtc/v3"
	"webrtc-xray/internal/domain"
	"time"
)

type PionWebRTCBuilder struct {}

func NewPionWebRTCBuilder() domain.WebRTCBuilder {
	return &PionWebRTCBuilder{}
}

func (b *PionWebRTCBuilder) CreateSession() (domain.WebRTCSession, error) {
	iceCandidates := []string{}

	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{
				URLs: []string{"stun:stun.l.google.com:19302"}, // production: заменить на ваш TURN
			},
		},
	}
	peerConnection, err := webrtc.NewPeerConnection(config)
	if err != nil {
		return domain.WebRTCSession{}, err
	}
	defer peerConnection.Close()

	peerConnection.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate != nil {
			iceCandidates = append(iceCandidates, candidate.ToJSON().Candidate)
		}
	})
	_, err = peerConnection.CreateDataChannel("data", nil)
	if err != nil {
		return domain.WebRTCSession{}, err
	}
	offer, err := peerConnection.CreateOffer(nil)
	if err != nil {
		return domain.WebRTCSession{}, err
	}
	if err := peerConnection.SetLocalDescription(offer); err != nil {
		return domain.WebRTCSession{}, err
	}

	// Ждём ICE Gathering complete
	for {
		if peerConnection.ICEGatheringState() == webrtc.ICEGatheringStateComplete {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	localSDP := ""
	if peerConnection.LocalDescription() != nil {
		localSDP = peerConnection.LocalDescription().SDP
	}

	return domain.WebRTCSession{
		SDP:           localSDP,
		ICECandidates: iceCandidates,
	}, nil
}
