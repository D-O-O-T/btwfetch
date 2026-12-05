package collect

import "context"

type Collector interface {
	Name() string
	Collect(ctx context.Context) ([]Field, error)
}

type Field struct {
	Name  string
	Value string
}

func (f Field) Valid() bool {
	return f.Name != "" && f.Value != ""
}
