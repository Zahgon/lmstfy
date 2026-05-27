package engine

import (
	"encoding"
)

type Job interface {
	Namespace() string
	Queue() string
	ID() string
	Body() []byte
	TTL() uint32
	Delay() uint32
	Tries() uint16
	ElapsedMS() int64
	Attributes() map[string]string

	encoding.TextMarshaler
}

type jobImpl struct {
	namespace  string
	queue      string
	id         string
	body       []byte
	ttl        uint32
	delay      uint32
	tries      uint16
	attributes map[string]string

	_elapsedMS int64
}

// NOTE: there is a trick in this factory, the delay is embedded in the jobID.
// By doing this we can delete the job that's located in hourly AOF, by placing
// a tombstone record in that AOF.
func NewJob(namespace, queue string, body []byte, attributes map[string]string, ttl, delay uint32, tries uint16, jobID string) Job {
	_ = "STUB: not implemented"
	return *new(Job)
}

func NewJobWithID(namespace, queue string, body []byte, attributes map[string]string, ttl uint32, tries uint16, jobID string) Job {
	_ = "STUB: not implemented"
	return *new(Job)
}

func (j *jobImpl) Namespace() string { _ = "STUB: not implemented"; return "" }

func (j *jobImpl) Queue() string { _ = "STUB: not implemented"; return "" }

func (j *jobImpl) ID() string { _ = "STUB: not implemented"; return "" }

func (j *jobImpl) Body() []byte { _ = "STUB: not implemented"; return nil }

func (j *jobImpl) TTL() uint32 { _ = "STUB: not implemented"; return 0 }

func (j *jobImpl) Delay() uint32 { _ = "STUB: not implemented"; return 0 }

func (j *jobImpl) Tries() uint16 { _ = "STUB: not implemented"; return 0 }

func (j *jobImpl) ElapsedMS() int64 { _ = "STUB: not implemented"; return 0 }

func (j *jobImpl) Attributes() map[string]string { _ = "STUB: not implemented"; return nil }

func (j *jobImpl) MarshalText() (text []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (j *jobImpl) GetDelayHour() uint16 { _ = "STUB: not implemented"; return 0 }
