package provider

// Содержит абстракции провайдера звонков (VK, Yandex Telemost и др.)

import "context"

type SDPInfo struct {
	SDP        string
	ICEUfrag   string
	ICEPwd     string
	Candidates []string
	Fingerprint string
}

type CallParams struct {
	AccountA    string
	AccountB    string
	// дополнительные поля: номер беседы/peer_id для vk и т.д.
}

type Provider interface {
	Login(ctx context.Context) error
	StartCall(ctx context.Context, params CallParams) (SDPInfo, SDPInfo, error) // return SDP/ICE для обеих сторон
	ExchangeIce(ctx context.Context, callID string, candA, candB []string) error
	BindDataChannel(ctx context.Context, callID string) (DataChannel, error) // возвращает DataChannel (io.ReadWriteCloser)
	Close(ctx context.Context, callID string) error
	ProviderName() string
}

type DataChannel interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
}
