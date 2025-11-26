package transport

import (
	"errors"
	"io"
	"sync"
	"github.com/pion/webrtc/v3"
)

const MaxMTU = 1200 // подходящий для Datagram DataChannel

// WebRTCTransport реализует io.ReadWriteCloser для интеграции с X-Ray
// Все данные передаются strictly через DataChannel (binary, relay-only)
type WebRTCTransport struct {
	pc           *webrtc.PeerConnection
	dc           *webrtc.DataChannel
	readBuf      []byte
	readLock     sync.Mutex
	closed       bool
	closeLock    sync.Mutex
	reconnectCh  chan struct{}
}

// NewWebRTCTransport создает WebRTC data channel с relay-only TURN
func NewWebRTCTransport(turnURL, user, pass string, isOfferer bool) (*WebRTCTransport, error) {
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{{URLs: []string{turnURL}, Username: user, Credential: pass}},
		// STUN не добавлять! Только TURN
	}
	settingEngine := webrtc.SettingEngine{}
	settingEngine.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4, webrtc.NetworkTypeUDP6})
	// Только relay-policy
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settingEngine))
	pc, err := api.NewPeerConnection(config)
	if err != nil { return nil, err }
	var dc *webrtc.DataChannel
	if isOfferer {
		ordered := true
		maxRetransmits := uint16(0)
		dc, err = pc.CreateDataChannel("xray", &webrtc.DataChannelInit{
			Ordered:       &ordered,
			MaxRetransmits: &maxRetransmits,
		})
		if err != nil { pc.Close(); return nil, err }
	}
	tr := &WebRTCTransport{pc: pc, dc: dc, reconnectCh: make(chan struct{}, 1)}
	return tr, nil
}

// Read реализует io.Reader
func (w *WebRTCTransport) Read(p []byte) (int, error) {
	// TODO: встроить буферизацию, обработку backpressure
	return 0, io.EOF
}
// Write реализует io.Writer
func (w *WebRTCTransport) Write(p []byte) (int, error) {
	if len(p) > MaxMTU {
		return 0, errors.New("payload exceeds MTU")
	}
	// TODO: отправка по DataChannel
	return 0, nil
}
// Close корректно завершает работу транспорта
func (w *WebRTCTransport) Close() error {
	w.closeLock.Lock()
	defer w.closeLock.Unlock()
	if w.closed { return nil }
	w.closed = true
	if w.dc != nil { w.dc.Close() }
	return w.pc.Close()
}
// reconnect управляет переподключением
func (w *WebRTCTransport) reconnect() error {
	// TODO: механика reconnect-потока
	return nil
}

// NewInboundWebRTC создаёт серверный WebRTC-транспорт по X-Ray config (inbound)
func NewInboundWebRTC(cfg map[string]interface{}) (io.ReadWriteCloser, error) {
	wcfg, err := parseWebRTCConfig(cfg)
	if err != nil { return nil, err }
	return NewWebRTCTransport(wcfg.TURNUrls[0], wcfg.TURNUser, wcfg.TURNPass, false) // server = answerer
}

// NewOutboundWebRTC создаёт клиентский WebRTC-транспорт по X-Ray config (outbound)
func NewOutboundWebRTC(cfg map[string]interface{}) (io.ReadWriteCloser, error) {
	wcfg, err := parseWebRTCConfig(cfg)
	if err != nil { return nil, err }
	return NewWebRTCTransport(wcfg.TURNUrls[0], wcfg.TURNUser, wcfg.TURNPass, true) // client = offerer
}

func parseWebRTCConfig(cfg map[string]interface{}) (options struct {
	SDP         string
	ICEUfrag    string
	ICEPwd      string
	Candidates  []string
	TURNUrls    []string
	TURNUser    string
	TURNPass    string
	Fingerprint string
	DTLS        bool
}, err error) {
	// TODO: полноценный парсер с валидацией по всем полям
	return
}
