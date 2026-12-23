// Package recorder saves raw MQTT messages to one file per UTC hour.
package recorder

import (
	"errors"
	"sync/atomic"
	"time"
)

const flushInterval = time.Second

type Message struct {
	ReceivedAt time.Time
	Topic      string
	Payload    []byte
}

type Recorder struct {
	queue chan Message
	out   hourWriter

	received atomic.Int64
	written  atomic.Int64
	dropped  atomic.Int64
}

type Counters struct {
	Received, Written, Dropped int64
	Queued                     int
}

func New(dir string, queueSize int) *Recorder {
	return &Recorder{
		queue: make(chan Message, queueSize),
		out:   hourWriter{dir: dir},
	}
}

// Push never blocks. It drops the message if the queue is full.
func (r *Recorder) Push(m Message) {
	r.received.Add(1)
	select {
	case r.queue <- m:
	default:
		r.dropped.Add(1)
	}
}

// Close lets Run finish the queued messages and return. Push must not be called after it.
func (r *Recorder) Close() {
	close(r.queue)
}

// Run writes queued messages until Close is called or a write fails.
func (r *Recorder) Run() error {
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case m, ok := <-r.queue:
			if !ok {
				return r.out.close()
			}
			if err := r.out.write(m); err != nil {
				return errors.Join(err, r.out.close())
			}
			r.written.Add(1)
		case <-ticker.C:
			if err := r.out.flush(); err != nil {
				return errors.Join(err, r.out.close())
			}
		}
	}
}

func (r *Recorder) Counters() Counters {
	return Counters{
		Received: r.received.Load(),
		Written:  r.written.Load(),
		Dropped:  r.dropped.Load(),
		Queued:   len(r.queue),
	}
}
