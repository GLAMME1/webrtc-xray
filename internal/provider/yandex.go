package provider

import (
	"context"
)

type YandexProvider struct {
	loggedIn bool
	// secure creds, playwright browser instance etc
}

func NewYandexProvider() *YandexProvider {
	return &YandexProvider{}
}

func (y *YandexProvider) Login(ctx context.Context) error {
	// TODO: логин в Яндекс.Телемост через playwright, secure-store
	return nil
}

func (y *YandexProvider) StartCall(ctx context.Context, params CallParams) (SDPInfo, SDPInfo, error) {
	// TODO: автоматизация звонка, извлечение SDP/ICE через playwright/puppeteer
	return SDPInfo{}, SDPInfo{}, nil
}

func (y *YandexProvider) ExchangeIce(ctx context.Context, callID string, candA, candB []string) error {
	// TODO: ICE управление через ws
	return nil
}

func (y *YandexProvider) BindDataChannel(ctx context.Context, callID string) (DataChannel, error) {
	// TODO: Канал передачи данных через DataChannel браузера (CDP/JS bridge)
	return nil, nil
}

func (y *YandexProvider) Close(ctx context.Context, callID string) error {
	// TODO: Завершение встречи через playwright
	return nil
}

func (y *YandexProvider) ProviderName() string { return "yandex" }
