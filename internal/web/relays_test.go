package web

import (
	"slices"
	"testing"
)

func TestSelectedRelays(t *testing.T) {
	tests := []struct {
		name    string
		values  []string
		want    []int
		wantErr bool
	}{
		{name: "single", values: []string{"3"}, want: []int{3}},
		{name: "sorted and deduplicated", values: []string{"7", "1", "7"}, want: []int{1, 7}},
		{name: "none", wantErr: true},
		{name: "unknown id", values: []string{"1", "9"}, wantErr: true},
		{name: "not a number", values: []string{"x"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectedRelays(tt.values)
			if (err != nil) != tt.wantErr {
				t.Fatalf("selectedRelays(%v) error = %v, wantErr %v", tt.values, err, tt.wantErr)
			}
			ids := make([]int, 0, len(got))
			for _, rl := range got {
				ids = append(ids, rl.ID)
			}
			if !tt.wantErr && !slices.Equal(ids, tt.want) {
				t.Errorf("selectedRelays(%v) = %v, want %v", tt.values, ids, tt.want)
			}
		})
	}
}
