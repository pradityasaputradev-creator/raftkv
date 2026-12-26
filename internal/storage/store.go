package storage

import "sync"

const (
	opPut byte = 1
	opDel byte = 2
)

type Store struct {
	mu   sync.RWMutex
	data map[string]string
	wal  *wal
}

func Open(path string) (*Store, error) {
	s := &Store{data: map[string]string{}}
	w, err := openWAL(path, s.apply)
	if err != nil {
		return nil, err
	}
	s.wal = w
	return s, nil
}

func (s *Store) apply(op byte, key, val string) {
	switch op {
	case opPut:
		s.data[key] = val
	case opDel:
		delete(s.data, key)
	}
}

func (s *Store) write(op byte, key, val string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.wal.append(op, key, val); err != nil {
		return err
	}
	s.apply(op, key, val)
	return nil
}

func (s *Store) Put(key, val string) error { return s.write(opPut, key, val) }
func (s *Store) Delete(key string) error   { return s.write(opDel, key, "") }

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

func (s *Store) Close() error { return s.wal.f.Close() }
