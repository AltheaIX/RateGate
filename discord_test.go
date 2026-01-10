package RateGate

import (
	"github.com/valyala/fasthttp"
	"net"
	"testing"
)

func startLocalServer() (string, func()) {
	// A raw fasthttp handler that does the bare minimum (0 allocs)
	handler := func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(fasthttp.StatusOK)
	}

	ln, _ := net.Listen("tcp", "127.0.0.1:0") // 0 means "pick a random free port"
	addr := "http://" + ln.Addr().String()

	go fasthttp.Serve(ln, handler)

	// Return the URL and a cleanup function to close the server
	return addr, func() { ln.Close() }
}

func TestSend(t *testing.T) {
	discord := NewDiscord("https://discord.com/api/webhooks/123123123123123/random")

	avgAllocs := testing.AllocsPerRun(
		5, func() {
			discord.Send("test")
		},
	)

	t.Log(avgAllocs)
}

func BenchmarkSend(b *testing.B) {
	url, cleanup := startLocalServer()
	defer cleanup()

	discord := NewDiscord(url)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		discord.Send("test")
	}
}

func BenchmarkIntegration(b *testing.B) {
	url, cleanup := startLocalServer()
	defer cleanup()

	discord := NewDiscord(url)
	dispatcher := NewDispatcher(5, discord)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dispatcher.Add("test")
	}

	dispatcher.Close()
	b.StopTimer()
}
