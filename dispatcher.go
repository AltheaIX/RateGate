package RateGate

import (
	"sync"
)

type Transport interface {
	Send(content string)
}

type Dispatcher struct {
	worker    int
	tasks     chan string
	wg        sync.WaitGroup
	transport Transport
}

func NewDispatcher(workerSize int, transport Transport) *Dispatcher {
	d := &Dispatcher{
		worker:    workerSize,
		tasks:     make(chan string, 100),
		wg:        sync.WaitGroup{},
		transport: transport,
	}

	d.Start()

	return d
}

func (d *Dispatcher) Start() {
	for i := 0; i < d.worker; i++ {
		go func() {
			for task := range d.tasks {
				d.transport.Send(task)
				d.wg.Done()
			}
		}()
	}
}

func (d *Dispatcher) Add(content string) {
	d.wg.Add(1)
	d.tasks <- content
}

func (d *Dispatcher) Close() {
	close(d.tasks)
	d.wg.Wait()
}
