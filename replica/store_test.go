package main

import "testing"

func TestVersionAndConflictResolution(t *testing.T) {
    s := NewStore(1)
    if _, _, _, _, found := s.Get("key"); found { t.Fatal("missing key reported present") }
    if !s.PutLocalWithMeta("key", "a", 1, 1, 100) { t.Fatal("initial write rejected") }
    if s.PutLocalWithMeta("key", "old", 0, 2, 200) { t.Fatal("older version accepted") }
    if !s.PutLocalWithMeta("key", "b", 1, 2, 200) { t.Fatal("newer timestamp rejected") }
    if !s.PutLocalWithMeta("key", "c", 1, 3, 200) { t.Fatal("replica tie-break rejected") }
    if s.PutLocalWithMeta("key", "d", 1, 2, 200) { t.Fatal("losing replica accepted") }
    value, version, timestamp, replica, found := s.Get("key")
    if !found || value != "c" || version != 1 || timestamp != 200 || replica != 3 { t.Fatal("unexpected stored metadata") }
    if s.GetNextVersion("key") != 2 { t.Fatal("wrong next version") }
}
