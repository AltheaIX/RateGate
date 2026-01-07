package RateGate

import "testing"

func BenchmarkDispatcherAdd(b *testing.B) {
	d := NewDispatcher()
	defer d.Close()

	for i := 0; i < b.N; i++ {
		d.Add("hello")
	}
}
