package schemareg

import (
	"sync"
	"time"

	"github.com/LYH2263/go-schemareg/internal/clock"
	"github.com/LYH2263/go-schemareg/internal/compat"
	"github.com/LYH2263/go-schemareg/internal/store"
)

const (
	defaultMaxVersions = 4096
)

// Registry Schema 注册中心。零值不可用，必须经 New 构造。
type Registry struct {
	mu sync.Mutex

	closed  bool
	clk     clock.Clock
	store   *store.Store
	checker compat.Checker

	persistPath string
	maxVersions int
	defaultMode CompatMode

	registers  uint64
	compatOK   uint64
	compatFail uint64
}

// New 构造 Registry。选项跑完后若 checker 仍为空则安装默认 CompatChecker。
func New(opts ...Option) *Registry {
	r := &Registry{
		clk:         clock.Real{},
		maxVersions: defaultMaxVersions,
		defaultMode: CompatBackward,
	}
	for _, o := range opts {
		if o != nil {
			o(r)
		}
	}
	if r.clk == nil {
		r.clk = clock.Real{}
	}
	if r.maxVersions < 1 {
		r.maxVersions = defaultMaxVersions
	}
	// 选项（含 WithCompatChecker(nil)）跑完后 checker 仍为空则安装默认检查器，
	// 否则 CheckCompat 会因 nil checker 而 panic。
	if r.checker == nil {
		r.checker = compat.NewDefaultChecker()
	}
	r.store = store.New(r.persistPath, r.clk, r.maxVersions)
	if r.persistPath != "" {
		_ = r.store.Load(r.persistPath)
	}
	return r
}

func (r *Registry) checkOpenLocked() error {
	if r.closed {
		return ErrClosed
	}
	// nil-after-close：Close 会把 store 置 nil，Register 不得再解引用。
	if r.store == nil {
		return ErrClosed
	}
	return nil
}

func (r *Registry) now() time.Time {
	if r.clk == nil {
		return time.Now().UTC()
	}
	return r.clk.Now()
}
