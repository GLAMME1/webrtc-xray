package app

import (
	"webrtc-xray/internal/domain"
)

type CallServiceImpl struct {
	webrtcBuilder    domain.WebRTCBuilder
	xrayConfigBuilder domain.XRayConfigBuilder
}

func NewCallService(wb domain.WebRTCBuilder, xb domain.XRayConfigBuilder) domain.CallService {
	return &CallServiceImpl{
		webrtcBuilder:    wb,
		xrayConfigBuilder: xb,
	}
}

func (s *CallServiceImpl) CreateCall(req domain.CallRequest) (domain.FullCallResponse, error) {
	var resp domain.FullCallResponse

	aSession, err := s.webrtcBuilder.CreateSession()
	if err != nil {
		return resp, err
	}
	bSession, err := s.webrtcBuilder.CreateSession()
	if err != nil {
		return resp, err
	}
	resp.A.WebRTC.SDP = aSession.SDP
	resp.A.WebRTC.ICECandidates = aSession.ICECandidates
	resp.A.XRayConf = s.xrayConfigBuilder.BuildConfig(aSession.SDP, aSession.ICECandidates)

	resp.B.WebRTC.SDP = bSession.SDP
	resp.B.WebRTC.ICECandidates = bSession.ICECandidates
	resp.B.XRayConf = s.xrayConfigBuilder.BuildConfig(bSession.SDP, bSession.ICECandidates)

	return resp, nil
}
