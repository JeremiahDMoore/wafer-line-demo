package fab

import (
	"sync"

	"github.com/JeremiahDMoore/fab2-go-project/internal/domain"
)

type Broker struct {
	mu      sync.RWMutex
	clients map[chan domain.Event]struct{}
}

func NewBroker() *Broker {
	return &Broker{clients: make(map[chan domain.Event]struct{})}
}

func (b *Broker) Subscribe() (<-chan domain.Event, func()) {
	ch := make(chan domain.Event, 4)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()

	cancel := func() {
		b.mu.Lock()
		if _, ok := b.clients[ch]; ok {
			delete(b.clients, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
	return ch, cancel
}

func (b *Broker) Publish(event domain.Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for client := range b.clients {
		select {
		case client <- event:
		default:
			// A slow browser should not block the equipment simulation.
		}
	}
}
