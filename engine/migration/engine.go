package migration

import (
	"io"

	"github.com/bitleak/lmstfy/engine"
)

type Engine struct {
	oldEngine engine.Engine
	newEngine engine.Engine
}

func NewEngine(old, new engine.Engine) engine.Engine {
	_ = "STUB: not implemented"
	return *new(engine.Engine)
}

func (e *Engine) Publish(job engine.Job) (jobID string, err error) {
	_ = "STUB: not implemented"
	return "", nil
}

// BatchConsume consume some jobs of a queue
func (e *Engine) BatchConsume(namespace string, queues []string, count, ttrSecond, timeoutSecond uint32) (jobs []engine.Job, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// During migration, we always prefer the old engine's data as we need to drain it

func (e *Engine) Consume(namespace string, queues []string, ttrSecond, timeoutSecond uint32) (job engine.Job, err error) {
	_ = "STUB: not implemented"
	return *new(engine.Job), nil
}

// During migration, we always prefer the old engine's data as we need to drain it

func (e *Engine) Delete(namespace, queue, jobID string) error {
	_ = "STUB: not implemented"
	return nil
}

func (e *Engine) Peek(namespace, queue, optionalJobID string) (job engine.Job, err error) {
	_ = "STUB: not implemented"
	return *new(engine.Job), nil
}

func (e *Engine) Size(namespace, queue string) (size int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) Destroy(namespace, queue string) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) PeekDeadLetter(namespace, queue string) (size int64, jobID string, err error) {
	_ = "STUB: not implemented"
	return 0, "", nil
}

// If both engines has deadletter, return the old engine's job ID

func (e *Engine) DeleteDeadLetter(namespace, queue string, limit int64) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) RespawnDeadLetter(namespace, queue string, limit, ttlSecond int64) (count int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// SizeOfDeadLetter return the queue size of dead letter
func (e *Engine) SizeOfDeadLetter(namespace, queue string) (size int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (e *Engine) Shutdown() { _ = "STUB: not implemented"; return }

func (e *Engine) DumpInfo(output io.Writer) error { _ = "STUB: not implemented"; return nil }
