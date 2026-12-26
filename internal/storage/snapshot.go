package storage

import "encoding/json"

func (s *Store) Dump() []byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, err := json.Marshal(s.data)
	if err != nil {
		panic(err)
	}
	return b
}

// Load hanya mengganti isi memori; WAL server dibuat ulang tiap start.
func (s *Store) Load(b []byte) error {
	m := map[string]string{}
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = m
	return nil
}
