package day01

import (
	"testing"

	"adgo/internal/aoc"
)

func TestPartsExample(t *testing.T) {
	aoc.RunPartsTest(t, "data/sample.txt", Part1, nil, "Part 1 : 186276", "")
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "frequency before value", input: "1\n1\n1\n2\n2\n3\n3\n100", want: "Part 1 : 6"},
		{name: "ties favor larger values", input: "10\n2\n2\n1\n3\n10", want: "Part 1 : 60"},
		{name: "negative values", input: "4\n-2\n-5\n3", want: "Part 1 : -24"},
		{name: "zero", input: "0\n0\n1\n2\n3", want: "Part 1 : 0"},
		{name: "large product", input: "10000000\n10000001\n10000002", want: "Part 1 : 1000000300000020000000"},
		{name: "invalid number", input: "1\n2\nnope\n3", wantErr: true},
		{name: "too few distinct", input: "1\n1\n2", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Part1(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Part1() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Part1() = %q, want %q", got, tt.want)
			}
		})
	}
}
