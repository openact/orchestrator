package core

import (
	"reflect"
	"testing"
)

func TestSplitArgs(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"spaces", "  a   b  ", []string{"a", "b"}},
		{"quoted path", `-path "C:\My Data\a.csv"`, []string{"-path", `C:\My Data\a.csv`}},
		{"escaped quote", `-n "a""b"`, []string{"-n", `a"b`}},
		{"mixed", `a b "c d" e`, []string{"a", "b", "c d", "e"}},
		{"unclosed quote", `a "b c`, []string{"a", "b c"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := splitArgs(c.in)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("splitArgs(%q) = %#v, want %#v", c.in, got, c.want)
			}
		})
	}
}

func TestBuildArgs(t *testing.T) {
	task := &Task{
		ExtraArgs: `-flag "a b"`,
		ConfigDir: `C:\cfg`,
		OutputDir: `C:\out`,
	}
	want := []string{"-flag", "a b", "-config-dir", `C:\cfg`, "-output-dir", `C:\out`}
	got := BuildArgs(task)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BuildArgs = %#v, want %#v", got, want)
	}
}
