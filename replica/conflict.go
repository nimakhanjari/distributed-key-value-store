package main

import (
	"log"
)

type WriteMetadata struct {
	ReplicaID int
	Timestamp int64 // Unix nano timestamp
}

// ResolveConflict decides which value wins when versions are equal but values differ
// Returns (winningValue, shouldReplace)
func ResolveConflict(key string, existingValue string, existingMeta WriteMetadata, 
                     newValue string, newMeta WriteMetadata) (string, bool) {
	
	log.Printf("[Conflict] Key=%s has conflicting writes: existing(v=%s from replica %d) vs new(v=%s from replica %d)",
		key, existingValue, existingMeta.ReplicaID, newValue, newMeta.ReplicaID)
	
	// Policy 1: Last-Write-Wins by timestamp (higher timestamp wins)
	if newMeta.Timestamp > existingMeta.Timestamp {
		log.Printf("[Conflict Resolution] Newer timestamp wins: %d > %d", newMeta.Timestamp, existingMeta.Timestamp)
		return newValue, true
	} else if existingMeta.Timestamp > newMeta.Timestamp {
		log.Printf("[Conflict Resolution] Existing timestamp is newer, keeping existing")
		return existingValue, false
	}
	
	// Policy 2: If timestamps are equal, higher replica ID wins
	if newMeta.ReplicaID > existingMeta.ReplicaID {
		log.Printf("[Conflict Resolution] Timestamps equal, higher replica ID wins: %d > %d", newMeta.ReplicaID, existingMeta.ReplicaID)
		return newValue, true
	} else if existingMeta.ReplicaID > newMeta.ReplicaID {
		log.Printf("[Conflict Resolution] Timestamps equal, existing replica ID is higher, keeping existing")
		return existingValue, false
	}
	
	// Policy 3: If everything is equal, keep existing (no change)
	log.Printf("[Conflict Resolution] Both writes identical, keeping existing")
	return existingValue, false
}
