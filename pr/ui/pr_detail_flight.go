package ui

import (
	"context"
	"sync"
	"time"
)

type detailEvent struct {
	name string
	data any
}

type detailFlight struct {
	mu     sync.Mutex
	events []detailEvent
	change chan struct{}
	result *prDetail
}

func (s *Server) loadSharedPRDetail(ctx context.Context, repo string, number int, emit detailEmitter) prDetail {
	key := SyncStatusKey(repo, number)
	if listed, ok := s.connectionPR(repo, number); ok {
		key = string(listed.Provider) + ":" + key
	}
	current := &detailFlight{change: make(chan struct{})}
	value, loaded := s.detailFlights.LoadOrStore(key, current)
	if !loaded {
		go func() {
			defer s.detailFlights.CompareAndDelete(key, current)
			// Keep a shared fetch alive if its first viewer leaves.
			fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			defer cancel()
			detail := s.loadPRDetail(fetchCtx, repo, number, prDetailFetch{Emit: current.publish})
			current.mu.Lock()
			current.result = &detail
			close(current.change)
			current.mu.Unlock()
		}()
	}
	return value.(*detailFlight).wait(ctx, emit)
}

func (flight *detailFlight) publish(name string, data any) {
	flight.mu.Lock()
	defer flight.mu.Unlock()
	flight.events = append(flight.events, detailEvent{name: name, data: data})
	close(flight.change)
	flight.change = make(chan struct{})
}

func (flight *detailFlight) wait(ctx context.Context, emit detailEmitter) prDetail {
	var read int
	for {
		flight.mu.Lock()
		events, change, result := flight.events[read:], flight.change, flight.result
		read = len(flight.events)
		flight.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return prDetail{Error: err.Error()}
		}
		if emit != nil {
			for _, event := range events {
				emit(event.name, event.data)
			}
		}
		if result != nil {
			return *result
		}
		select {
		case <-ctx.Done():
			return prDetail{Error: ctx.Err().Error()}
		case <-change:
		}
	}
}
