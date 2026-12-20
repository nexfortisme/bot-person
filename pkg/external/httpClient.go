package external

import (
	"net"
	"net/http"
	"time"
)

// Allow long generations, but release the conversation lock if the provider
// stalls after connecting. Leave time to retry a failed stream without streaming.
var llmHTTPClient = &http.Client{
	Timeout: 6 * time.Minute,
	Transport: &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        20,
		IdleConnTimeout:     90 * time.Second,
	},
}
