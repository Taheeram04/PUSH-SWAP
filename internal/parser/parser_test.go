package parser

import (
	"reflect"
	"testing"
)

func TestParseAndValidate(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []int
		wantErr bool
	}{
		{"multiple args", []string{"1", "2", "3"}, []int{1, 2, 3}, false},
		{"space separated in one arg", []string{"1 2 3"}, []int{1, 2, 3}, false},
		{"mixed whitespace and blanks", []string{" 1  2", "", "\t3\n"}, []int{1, 2, 3}, false},
		{"negative numbers", []string{"-1 2 -3"}, []int{-1, 2, -3}, false},
		{"empty input", []string{}, nil, false},
		{"only whitespace args", []string{"  ", "\t"}, nil, false},
		{"duplicate across args", []string{"1", "2", "1"}, nil, true},
		{"duplicate within arg", []string{"1 2 1"}, nil, true},
		{"non-numeric token", []string{"1", "abc"}, nil, true},
		{"float-like token", []string{"1.5"}, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAndValidate(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
