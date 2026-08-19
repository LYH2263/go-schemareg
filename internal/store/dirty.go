package store

import "encoding/json"

func (s *Store) markDirtyLocked() {
	s.dirty = true
	s.buf = nil
}

func (s *Store) buildSnapshotLocked() ([]byte, error) {
	snap := SnapshotFile{Subjects: map[string][]SnapshotEntry{}}
	for name, sd := range s.subjects {
		list := make([]SnapshotEntry, 0, len(sd.Versions))
		for _, ent := range sd.Versions {
			list = append(list, SnapshotEntry{
				Version:   ent.Version,
				Schema:    string(ent.Schema),
				Type:      ent.Type,
				CreatedAt: ent.CreatedAt,
			})
		}
		snap.Subjects[name] = list
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}
	return raw, nil
}
