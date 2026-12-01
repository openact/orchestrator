// Package events provides a minimal in-process event bus with a bounded
// replay buffer, used by the web transport to fan status/log events out to
// SSE clients and let late joiners catch up on recent state.
package events

import "sync"

// Event is a single typed message.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
	Seq  uint64 `json:"seq"`
}

// Bus fans events out to subscribers and keeps a bounded replay buffer.
type Bus struct {
	mu       sync.Mutex
	seq      uint64
	subs     map[chan Event]struct{}
	ring     []Event
	ringSize int
}

// New creates a bus with a bounded replay buffer of size ringSize.
func New(ringSize int) *Bus {
	if ringSize < 1 {
		ringSize = 1
	}
	return &Bus{subs: make(map[chan Event]struct{}), ringSize: ringSize}
}

// Subscribe registers a new subscriber and returns its channel plus a cancel
// func. The channel is buffered; Publish never blocks on a slow subscriber
// (the replay buffer lets late joiners catch up instead).
func (b *Bus) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 128)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		delete(b.subs, ch)
		b.mu.Unlock()
	}
}

// Publish assigns a sequence number and fans the event out to all
// subscribers. Subscribers whose buffer is full miss this event.
func (b *Bus) Publish(typ string, data any) {
	b.mu.Lock()
	b.seq++
	ev := Event{Type: typ, Data: data, Seq: b.seq}
	b.ring = append(b.ring, ev)
	if len(b.ring) > b.ringSize {
		b.ring = b.ring[len(b.ring)-b.ringSize:]
	}
	for ch := range b.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	b.mu.Unlock()
}

// Replay returns a copy of the recent events, oldest first.
func (b *Bus) Replay() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Event, len(b.ring))
	copy(out, b.ring)
	return out
}

// Clients returns the number of active subscribers.
func (b *Bus) Clients() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs)
}
