package store

import (
	"io"
	"os"
)

// fileHandle 封装可 Sync/Close 的文件。
type fileHandle struct {
	f *os.File
}

func openFile(path string) (*fileHandle, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	return &fileHandle{f: f}, nil
}

func (h *fileHandle) Write(p []byte) (int, error) {
	if h == nil || h.f == nil {
		return 0, io.ErrClosedPipe
	}
	if err := h.f.Truncate(0); err != nil {
		return 0, err
	}
	if _, err := h.f.Seek(0, 0); err != nil {
		return 0, err
	}
	return h.f.Write(p)
}

func (h *fileHandle) Sync() error {
	if h == nil || h.f == nil {
		return nil
	}
	return h.f.Sync()
}

func (h *fileHandle) Close() error {
	if h == nil || h.f == nil {
		return nil
	}
	err := h.f.Close()
	h.f = nil
	return err
}
