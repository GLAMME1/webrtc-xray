package provider

import (
	"context"
)

type VKProvider struct {
	loggedIn bool
	// secure creds, playwright browser instance etc
}

func NewVKProvider() *VKProvider {
	return &VKProvider{}
}

func (v *VKProvider) Login(ctx context.Context) error {
	// TODO: login using encrypted creds via Playwright
	return nil
}

func (v *VKProvider) StartCall(ctx context.Context, params CallParams) (SDPInfo, SDPInfo, error) {
	// TODO: через playwright, автоматизировать звонки, вытащить SDP/ICE из WebSocket или JS DOM
	return SDPInfo{}, SDPInfo{}, nil
}

func (v *VKProvider) ExchangeIce(ctx context.Context, callID string, candA, candB []string) error {
	// TODO: управление ICE-кандидатами через ws автоматизацию
	return nil
}

func (v *VKProvider) BindDataChannel(ctx context.Context, callID string) (DataChannel, error) {
	// TODO: канал передачи данных из webview
	return nil, nil
}

func (v *VKProvider) Close(ctx context.Context, callID string) error {
	// TODO: завершение звонка через playwright
	return nil
}

func (v *VKProvider) ProviderName() string { return "vk" }
