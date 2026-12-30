package repository

import "testing"

func TestPageBounds(t *testing.T) {
	for _, tc := range []struct {
		skip, take    int32
		offset, limit int
	}{
		{-5, -2, 0, 20}, {0, 0, 0, 20}, {4, 1, 4, 1}, {14, 100, 14, 100}, {21, 1000, 21, 100},
	} {
		offset, limit := pageBounds(tc.skip, tc.take)
		if offset != tc.offset || limit != tc.limit {
			t.Errorf("pageBounds(%d,%d) = %d,%d", tc.skip, tc.take, offset, limit)
		}
	}
}
