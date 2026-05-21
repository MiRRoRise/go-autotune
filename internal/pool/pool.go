package pool

import (
	"sync"
	"sync/atomic"
)

type Task func()

type WorkerPool struct {
	tasks        chan Task
	removeWorker chan struct{}
	wg           sync.WaitGroup
	quit         chan struct{} 
	workers      atomic.Int32  
	mu           sync.Mutex
	started      bool
}

func NewWorkerPool(queueSize int) *WorkerPool {
	return &WorkerPool{
		tasks:        make(chan Task, queueSize),
		removeWorker: make(chan struct{}, 100),
		quit:         make(chan struct{}),
	}
}

func (p *WorkerPool) Start(initialWorkers int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		return
	}
	p.started = true
	for i := 0; i < initialWorkers; i++ {
		p.addWorker()
	}
}


func (p *WorkerPool) Submit(task Task) bool {
	select {
	case p.tasks <- task:
		return true
	default:
		return false
	}
}

func (p *WorkerPool) SetWorkers(target int) {
	current := int(p.workers.Load())

	if target == current {
		return
	}

	if target > current {
		for i := 0; i < target-current; i++ {
			p.addWorker()
		}
		return
	}

	toRemove := current - target
	for i := 0; i < toRemove; i++ {
		select {
		case p.removeWorker <- struct{}{}:
		default:
		}
	}
}

func (p *WorkerPool) addWorker() {
	p.wg.Add(1)
	p.workers.Add(1)
	go func() {
		defer p.wg.Done()
		defer p.workers.Add(-1)
		for {
			select {
			case task := <-p.tasks:
				if task == nil {
					return
				}
				task()
			case <-p.removeWorker:
				return
			case <-p.quit:
				return
			}
		}
	}()
}

func (p *WorkerPool) Workers() int {
	return int(p.workers.Load())
}

func (p *WorkerPool) QueueLen() int {
	return len(p.tasks)
}

func (p *WorkerPool) Stop() {
	close(p.quit)
	p.wg.Wait()
}
