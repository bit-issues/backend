package db

import (
	"errors"
	"fmt"
	"math"

	"github.com/uptrace/bun"
)

// ErrCountOverflow indicates a row count that does not fit in an int
// (possible on 32-bit builds for counts above [math.MaxInt32]).
var ErrCountOverflow = errors.New("row count overflows int")

// CountToInt converts a bun ScanAndCount total to int, rejecting values
// that would wrap on 32-bit platforms instead of silently truncating.
func CountToInt(total int64) (int, error) {
	if total < 0 || total > math.MaxInt {
		return 0, fmt.Errorf("%w: %d", ErrCountOverflow, total)
	}
	return int(total), nil
}

type DefaultPagination interface {
	DefaultLimit() int
	MaxLimit() int
}

type Pagination[T DefaultPagination] struct {
	def T

	limit  int
	offset int
}

func NewPagination[T DefaultPagination](limit, offset int) *Pagination[T] {
	var def T
	return &Pagination[T]{
		def:    def,
		limit:  limit,
		offset: offset,
	}
}

func (p *Pagination[T]) Limit() int {
	if p == nil {
		var def T
		return def.DefaultLimit()
	}

	if p.limit <= 0 {
		p.limit = p.def.DefaultLimit()
	}
	if p.limit > p.def.MaxLimit() {
		p.limit = p.def.MaxLimit()
	}

	return p.limit
}

func (p *Pagination[T]) Offset() int {
	if p == nil {
		return 0
	}

	if p.offset < 0 {
		p.offset = 0
	}
	return p.offset
}

func (p *Pagination[T]) Apply(query *bun.SelectQuery) *bun.SelectQuery {
	return query.Limit(int64(p.Limit())).Offset(int64(p.Offset()))
}
