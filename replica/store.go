package main

import (
	"sync"
)

type KeyValue struct {
	Value     string
	Version   int
	Timestamp int64  
	ReplicaID int  
}

type Store struct {
	mu          sync.RWMutex
	data        map[string]KeyValue
	replicaID   int  // Track which replica this store belongs to
}

func NewStore(replicaID int) *Store {
	return &Store{
		data:      make(map[string]KeyValue),
		replicaID: replicaID,
	}
}

// Get returns value, version, timestamp, replicaID, and a bool if exists
func (s *Store) Get(key string) (string, int, int64, int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	kv, ok := s.data[key]
	if !ok {
		return "", 0, 0, 0, false
	}
	return kv.Value, kv.Version, kv.Timestamp, kv.ReplicaID, true
}

// PutLocalWithMeta updates only if newVersion > current version
// OR if versions are equal, uses conflict resolution
// Returns true if updated, false if rejected
func (s *Store) PutLocalWithMeta(key, value string, newVersion int, senderReplicaID int, timestamp int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	cur, ok := s.data[key]
	if !ok {
		// New key: just insert
		s.data[key] = KeyValue{
			Value:     value,
			Version:   newVersion,
			Timestamp: timestamp,
			ReplicaID: senderReplicaID,
		}
		return true
	}
	
	// Case 1: Newer version - always accept
	if newVersion > cur.Version {
		s.data[key] = KeyValue{
			Value:     value,
			Version:   newVersion,
			Timestamp: timestamp,
			ReplicaID: senderReplicaID,
		}
		return true
	}
	
	// Case 2: Same version - potential conflict
	if newVersion == cur.Version {
		// If values are same, no conflict
		if cur.Value == value {
			return false // No change needed
		}
		
		// Conflict: same version, different values
		existingMeta := WriteMetadata{
			ReplicaID: cur.ReplicaID,
			Timestamp: cur.Timestamp,
		}
		newMeta := WriteMetadata{
			ReplicaID: senderReplicaID,
			Timestamp: timestamp,
		}
		
		winningValue, shouldReplace := ResolveConflict(key, cur.Value, existingMeta, value, newMeta)
		if shouldReplace {
			s.data[key] = KeyValue{
				Value:     winningValue,
				Version:   newVersion,
				Timestamp: timestamp,
				ReplicaID: senderReplicaID,
			}
			return true
		}
		return false
	}
	
	// Case 3: Older version - reject
	return false
}

// GetNextVersion returns the next version number for a key
func (s *Store) GetNextVersion(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cur, ok := s.data[key]
	if !ok {
		return 1
	}
	return cur.Version + 1
}
