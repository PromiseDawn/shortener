package base62_test

import (
	"shortener/pkg/base62"
	"testing"
)

func TestInt2String(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		seq  uint64
		want string
	}{
		{name: "case0",seq: 0,want: "0"},
		{name: "case1",seq: 1,want: "1"},
		{name: "case62",seq: 62,want: "10"},
		{name: "case06347",seq: 6347,want: "1En"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := base62.Int2String(tt.seq)
			if got != tt.want {
				t.Errorf("Int2String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestString2Int(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want uint64
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := base62.String2Int(tt.s)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("String2Int() = %v, want %v", got, tt.want)
			}
		})
	}
}
