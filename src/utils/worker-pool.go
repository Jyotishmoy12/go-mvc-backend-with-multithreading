package utils

import "sync"


type WorkerPool struct {
	wg    sync.WaitGroup
	tasks chan func()
}

// Constructor
func NewWorkerPool(workerCount int) *WorkerPool {
	pool := &WorkerPool{
		tasks: make(chan func()),
	}

	pool.start(workerCount)
	return pool
}

// Start workers
func (p *WorkerPool) start(workerCount int) {
	for i := 0; i < workerCount; i++ {
		go func() {
			for task := range p.tasks {
				task()
				p.wg.Done()
			}
		}()
	}
}

// Submit task
func (p *WorkerPool) Submit(task func()) {
	p.wg.Add(1)
	p.tasks <- task
}

// Wait for all tasks
func (p *WorkerPool) Wait() {
	p.wg.Wait()
}

// Graceful shutdown
func (p *WorkerPool) Close() {
	close(p.tasks)
}
