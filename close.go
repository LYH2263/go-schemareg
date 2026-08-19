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
		// 正确顺序：先 Flush/Sync 脏缓冲落盘，再 Close 释放 writer。
		// 反过来（先 Close 再 Flush）会把 store 置 closed，Flush/Sync 直接返回
		// ErrClosed，注册后未手动 Flush 的 subject（如管理页注册的 payment.v2）
		// 会在滚动升级关停时丢掉 dirty 缓冲。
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
	return first
}

// Closed 报告 Registry 是否已关闭。
func (r *Registry) Closed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}
