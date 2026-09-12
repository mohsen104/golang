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

func main() {
	var wg sync.WaitGroup

	queue := NewQueue(10)

	registry := NewHandlerRegistry()

	registry.Register("email", &EmailHandler{})
	registry.Register("sms", &SMSHandler{})

	worker := &Worker{
		ID:       "1",
		queue:    queue,
		registry: registry,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	wg.Add(1)
	go func() {
		defer wg.Done()
		worker.Start(ctx)
	}()

	queue.Enqueue(Job{ID: "1", Type: "email"})
	queue.Enqueue(Job{ID: "2", Type: "sms"})

	<-ctx.Done()

	wg.Wait()

	fmt.Println("Shutdown complete")
}
