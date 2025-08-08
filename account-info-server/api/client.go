package api

import (
	"net/http"
	"net/url"
	"time"
)

// 返回一个使用 Whistle 代理的 HTTP 客户端
func getProxyClient() *http.Client {
	proxyURL, _ := url.Parse("http://127.0.0.1:8899") // Whistle 代理地址
	return &http.Client{
		Timeout: time.Second * 10,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		},
	}
}
