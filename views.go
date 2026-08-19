package schemareg

import (
	"github.com/LYH2263/go-schemareg/internal/bytesclone"
	ierr "github.com/LYH2263/go-schemareg/internal/errors"
	"github.com/LYH2263/go-schemareg/internal/parse"
	"github.com/LYH2263/go-schemareg/internal/subject"
)

// SchemaView 只读视图。
type SchemaView struct {
	Subject   string
	Version   int
	Type      SchemaType
	Schema    []byte
	CreatedAt int64
}

// GetView 返回带类型识别的视图。
func (r *Registry) GetView(name string, version int) (SchemaView, error) {
	if err := subject.Validate(name); err != nil {
		return SchemaView{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return SchemaView{}, err
	}
	raw, ok := r.store.Get(name, version)
	if !ok {
		return SchemaView{}, ierr.Wrapf(ierr.ErrNotFound, "subject=%s version=%d", name, version)
	}
	kind := parse.Detect(raw)
	return SchemaView{
		Subject: name,
		Version: version,
		Type:    SchemaType(kind),
		Schema:  bytesclone.CloneBytes(raw),
	}, nil
}

// SubjectSummary subject 摘要。
type SubjectSummary struct {
	Name          string
	LatestVersion int
	VersionCount  int
}

// Summarize 列出全部 subject 摘要。
func (r *Registry) Summarize() ([]SubjectSummary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkOpenLocked(); err != nil {
		return nil, err
	}
	names := r.store.ListSubjects()
	out := make([]SubjectSummary, 0, len(names))
	for _, name := range names {
		vers, ok := r.store.ListVersions(name)
		if !ok {
			continue
		}
		latest := 0
		if len(vers) > 0 {
			latest = vers[len(vers)-1]
		}
		out = append(out, SubjectSummary{Name: name, LatestVersion: latest, VersionCount: len(vers)})
	}
	return out, nil
}
