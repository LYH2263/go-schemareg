package schemareg

// Close 先 Flush/Sync 脏缓冲与文件，再关闭底层 writer，最后把 store 置 nil。
// 之后 Register / GetSchema 返回 ErrClosed，不会解引用 nil store。
func (r *Registry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true

	var first error
	if r.store != nil {
		// 正确性钩子：先 Flush 再 Sync/Close，不要先丢 dirty writer。
		if err := r.store.Flush(); err != nil && first == nil {
			first = err
		}
		if err := r.store.Sync(); err != nil && first == nil {
			first = err
		}
		if err := r.store.Close(); err != nil && first == nil {
			first = err
		}
	}
	// nil-after-close
	r.store = nil
	r.checker = nil
	return first
}

// Closed 报告 Registry 是否已关闭。
func (r *Registry) Closed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}
