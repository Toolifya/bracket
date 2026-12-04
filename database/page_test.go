package database

import "testing"

func TestNewPageNormalizes(t *testing.T) {
	tests := []struct {
		number, size int
		want         Page
	}{
		{0, 0, Page{Number: 1, Size: DefaultPageSize}},
		{-3, -1, Page{Number: 1, Size: DefaultPageSize}},
		{2, 10, Page{Number: 2, Size: 10}},
		{3, MaxPageSize + 1, Page{Number: 3, Size: MaxPageSize}},
	}
	for _, test := range tests {
		if got := NewPage(test.number, test.size); got != test.want {
			t.Errorf("NewPage(%d, %d) = %+v, want %+v", test.number, test.size, got, test.want)
		}
	}
}

func TestPageOffsetAndLimit(t *testing.T) {
	if got := (Page{Number: 1, Size: 20}).Offset(); got != 0 {
		t.Errorf("first offset = %d", got)
	}
	if got := (Page{Number: 3, Size: 10}).Offset(); got != 20 {
		t.Errorf("third offset = %d", got)
	}
	if got := (Page{}).Limit(); got != DefaultPageSize {
		t.Errorf("zero limit = %d", got)
	}
	if got := (Page{}).Offset(); got != 0 {
		t.Errorf("zero offset = %d", got)
	}
}

func TestSelectPaginate(t *testing.T) {
	assertBuild(t, Table("anime").Paginate(NewPage(3, 10)),
		"SELECT * FROM anime LIMIT ? OFFSET ?", 10, 20)
	assertBuild(t, Table("anime").Paginate(Page{}),
		"SELECT * FROM anime LIMIT ? OFFSET ?", DefaultPageSize, 0)
}

func TestSelectPaginateCapsSize(t *testing.T) {
	assertBuild(t, Table("anime").Paginate(NewPage(1, 1000)),
		"SELECT * FROM anime LIMIT ? OFFSET ?", MaxPageSize, 0)
}
