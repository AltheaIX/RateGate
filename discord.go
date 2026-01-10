package RateGate

import (
	"bytes"
	"crypto/tls"
	"github.com/valyala/fasthttp"
	"net/http"
	"sync"
	"time"
)

type Discord struct {
	client    *http.Client
	semaphore chan struct{}

	url string
}

type Transport interface {
	Send(content string)
}

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

type EmbedRequest struct {
	Content string `json:"content"`
}

var client = &fasthttp.Client{
	MaxConnsPerHost:     512,              // Allow more simultaneous pipes to Discord
	MaxIdleConnDuration: 30 * time.Second, // Keep the pipe open for 30s of silence
	TLSConfig: &tls.Config{
		ClientSessionCache: tls.NewLRUClientSessionCache(64), // Caches the TLS "handshake" so next time is 0ms
	},
	NoDefaultUserAgentHeader:      true,
	DisableHeaderNamesNormalizing: true,
	Dial: (&fasthttp.TCPDialer{
		Concurrency:      4096,
		DNSCacheDuration: time.Hour,
	}).Dial,
}

var headerContentTypeJSON = []byte("application/json")

func NewDiscord(url string) Transport {

	return &Discord{
		url: url,
	}
}

func (d *Discord) Send(content string) {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf)
	buf.WriteString(`{"content":"`)
	buf.WriteString(content)
	buf.WriteString(`"}`)

	req := fasthttp.AcquireRequest()
	req.SetRequestURI(d.url)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentTypeBytes(headerContentTypeJSON)
	req.SetBodyRaw(buf.Bytes())

	resp := fasthttp.AcquireResponse()
	_ = client.Do(req, resp)
	fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)
}
