package models

import (
	"errors"
	"testing"
)

func TestPagination_Offset(t *testing.T) {
	tests := []struct {
		name    string
		pag     Pagination
		want    int
		wantErr bool
	}{
		{name: "first_page", pag: Pagination{Page: 1, Limit: 10}, want: 0},
		{name: "third_page", pag: Pagination{Page: 3, Limit: 5}, want: 10},
		{name: "zero_page", pag: Pagination{Page: 0, Limit: 10}, wantErr: true},
		{name: "zero_limit", pag: Pagination{Page: 1, Limit: 0}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.pag.Offset()

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidPagination) {
					t.Fatalf("got error: %v, want: %v", err, ErrInvalidPagination)
				}
				return
			}

			if err != nil {
				t.Fatalf("got error: %v", err)
			}

			if got != tt.want {
				t.Errorf("got: %d, want: %d", got, tt.want)
			}
		})
	}
}

func TestPagination_TotalPages(t *testing.T) {
	tests := []struct {
		name  string
		pag   Pagination
		total int
		want  int
	}{
		{name: "exact", pag: Pagination{Limit: 5}, total: 10, want: 2},
		{name: "rounded_up", pag: Pagination{Limit: 5}, total: 11, want: 3},
		{name: "empty", pag: Pagination{Limit: 5}, total: 0, want: 1},
		{name: "zero_limit", pag: Pagination{Limit: 0}, total: 10, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.pag.TotalPages(tt.total); got != tt.want {
				t.Errorf("got: %d, want: %d", got, tt.want)
			}
		})
	}
}
