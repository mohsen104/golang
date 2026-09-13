package main

import (
	"context"
	"fmt"
	"os/signal"
	"sync"
	"syscall"
)

type Job struct {
	ID   string
	Type string
}

type JobHandler interface {
	Handle(job Job)
}

type HandlerRegistry interface {
	Register(jobType string, handler JobHandler)
	GetHandler(jobType string) JobHandler
}

type HandlerRegistryImpl struct {
	handlers map[string]JobHandler
}

func NewHandlerRegistry() *HandlerRegistryImpl {
	return &HandlerRegistryImpl{
		handlers: make(map[string]JobHandler),
	}
}

func (r *HandlerRegistryImpl) Register(jobType string, handler JobHandler) {
	r.handlers[jobType] = handler
}

func (r *HandlerRegistryImpl) GetHandler(jobType string) JobHandler {
	return r.handlers[jobType]
}

type Queue struct {
	jobs chan Job
}

func NewQueue(capacity int) *Queue {
	return &Queue{
		jobs: make(chan Job, capacity),
	}
}

func (q *Queue) Enqueue(job Job) {
	q.jobs <- job
}

func (q *Queue) Dequeue() Job {
	return <-q.jobs
}

type Worker struct {
	ID       string
	queue    *Queue
	registry HandlerRegistry
}

func (w *Worker) Start(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return

		case job := <-w.queue.jobs:
			handler := w.registry.GetHandler(job.Type)

			if handler == nil {
				fmt.Println("No handler found for:", job.Type)
				continue
			}

			fmt.Println("Worker", w.ID, "received job:", job.ID)

			handler.Handle(job)
		}
	}
}

type EmailHandler struct{}

func (h *EmailHandler) Handle(job Job) {
	fmt.Println("Sending email for job:", job.ID)
}

type SMSHandler struct{}

func (h *SMSHandler) Handle(job Job) {
	fmt.Println("Sending SMS for job:", job.ID)
}

type WorkerPool struct {
	workers []*Worker
	wg      sync.WaitGroup
}

func NewWorkerPool(
	queue *Queue,
	registry HandlerRegistry,
	numWorkers int,
) *WorkerPool {
	workers := make([]*Worker, numWorkers)

	for i := 0; i < numWorkers; i++ {
		workers[i] = &Worker{
			ID:       fmt.Sprintf("worker-%d", i+1),
			queue:    queue,
			registry: registry,
		}
	}

	return &WorkerPool{
		workers: workers,
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	for _, worker := range p.workers {
		p.wg.Add(1)

		go func(worker *Worker) {
			defer p.wg.Done()

			worker.Start(ctx)
		}(worker)
	}
}

func (p *WorkerPool) Wait() {
	p.wg.Wait()
}

func main() {
	queue := NewQueue(10)

	registry := NewHandlerRegistry()

	registry.Register("email", &EmailHandler{})
	registry.Register("sms", &SMSHandler{})

	pool := NewWorkerPool(queue, registry, 5)

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	pool.Start(ctx)

	queue.Enqueue(Job{ID: "1", Type: "email"})
	queue.Enqueue(Job{ID: "2", Type: "sms"})
	queue.Enqueue(Job{ID: "3", Type: "email"})
	queue.Enqueue(Job{ID: "4", Type: "sms"})
	queue.Enqueue(Job{ID: "5", Type: "email"})
	queue.Enqueue(Job{ID: "6", Type: "sms"})
	queue.Enqueue(Job{ID: "7", Type: "email"})
	queue.Enqueue(Job{ID: "8", Type: "sms"})
	queue.Enqueue(Job{ID: "9", Type: "email"})
	queue.Enqueue(Job{ID: "10", Type: "sms"})

	<-ctx.Done()

	pool.Wait()

	fmt.Println("Shutdown complete")
}
