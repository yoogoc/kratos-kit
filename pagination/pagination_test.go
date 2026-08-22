package pagination

import "testing"

func TestOrderBy(t *testing.T) {
	got := ParseOrderBy("created_at desc, name")
	if len(got) != 2 || !got[0].Desc || got[1].Desc {
		t.Fatalf("unexpected order: %#v", got)
	}
	if value := FormatOrderBy(got); value != "created_at desc, name asc" {
		t.Fatalf("format = %q", value)
	}
}

func TestOptions(t *testing.T) {
	got := ApplyListOptions(WithPage(2), WithPageSize(50))
	if got.Page != 2 || got.PageSize != 50 {
		t.Fatalf("options = %#v", got)
	}
}
