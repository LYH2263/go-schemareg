package schemareg

// Stats 返回当前计数快照。
func (r *Registry) Stats() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := Stats{
		Registers:  r.registers,
		CompatOK:   r.compatOK,
		CompatFail: r.compatFail,
		Closed:     r.closed,
		Persist:    r.persistPath,
	}
	if r.store != nil {
		s.Subjects, s.Versions = r.store.Counts()
	}
	return s
}
