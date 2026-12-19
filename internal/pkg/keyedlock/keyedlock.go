package keyedlock

import "sync"

type Locks struct {
	mu    sync.Mutex
	locks map[string]*lock
}

type lock struct {
	mu   sync.Mutex
	refs int
}

func New() *Locks {
	return &Locks{
		locks: make(map[string]*lock),
	}
}

func (l *Locks) Lock(key string) func() {
	l.mu.Lock()

	item, ok := l.locks[key]
	if !ok {
		item = &lock{}
		l.locks[key] = item
	}
	item.refs++

	l.mu.Unlock()

	item.mu.Lock()

	return func() {
		item.mu.Unlock()

		l.mu.Lock()
		item.refs--
		if item.refs == 0 {
			delete(l.locks, key)
		}
		l.mu.Unlock()
	}
}
