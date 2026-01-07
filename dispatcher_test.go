package RateGate

import (
	"testing"
)

type MockTransport struct{}

func (MockTransport) Send(content string) {}

func BenchmarkDispatcherAdd(b *testing.B) {
	t := MockTransport{}
	d := NewDispatcher(5, t)
	defer d.Close()

	for i := 0; i < b.N; i++ {
		d.Add("hello")
	}
}
