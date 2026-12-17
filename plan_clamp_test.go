package main

import "testing"

func TestBuildPlanClamp(t *testing.T) {
	tests := []struct {
		name   string
		header Header
		want   int
	}{
		{name: "freelist within bounds", header: Header{PageSize: 1024, PageCount: 40, FreelistPages: 12}, want: 12},
		{name: "freelist above page count", header: Header{PageSize: 1024, PageCount: 40, FreelistPages: 90}, want: 40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildPlan(tc.header, 25)
			if got.Reclaimable != tc.want {
				t.Fatalf("reclaimable = %d, want %d", got.Reclaimable, tc.want)
			}
			if got.PagesAfter < 0 {
				t.Fatalf("pages after = %d, want zero or more", got.PagesAfter)
			}
		})
	}
}
