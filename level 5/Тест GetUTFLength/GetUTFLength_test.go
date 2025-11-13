package main

import (
	"testing"
)

func TestGetUTFLength(t *testing.T) {
	cases := []struct {
		name    string
		value   []byte
		want    int
		wantErr error
	}{
		{
			name:    "1 test",
			value:   []byte(abc),
			want:    3,
			wantErr: nil,
		},
		{
			name:    "2 test",
			value:   []byte(0xff),
			want:    0,
			wantErr: ErrInvalidUTF8,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetUTFLength(tc.value)
			if got != tc.want {
				t.Errorf("GetUTFLength(%v)=%v, want %v", tc.value, got, tc.want)
			}
			if err != tc.wantErr {
				t.Errorf("GetUTFLength(%v) error=%v, want %v", tc.value, err, tc.wantErr)
			}
		})
	}
}
