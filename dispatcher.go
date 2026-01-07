package RateGate

import (
	"sync"
)

type Transport interface {
	Send(content string)
}

type Dispatcher struct {
	sem   chan struct{}
	tasks chan string
	wg    sync.WaitGroup
}

func NewDispatcher() *Dispatcher {
	d := &Dispatcher{
		sem:   make(chan struct{}, 5),
		tasks: make(chan string, 100),
		wg:    sync.WaitGroup{},
	}

	go d.Start()

	return d
}

func (d *Dispatcher) Start() {
	for task := range d.tasks {
		d.sem <- struct{}{}
		d.wg.Add(1)

		go func(task string) {
			defer func() {
				<-d.sem
				d.wg.Done()
			}()
		}(task)
	}
}

func (d *Dispatcher) Add(content string) {
	d.tasks <- content
}

func (d *Dispatcher) Close() {
	close(d.tasks)
	d.wg.Wait()
}
