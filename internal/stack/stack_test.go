package stack

import (
	"reflect"
	"testing"
)

func TestStackOps(t *testing.T) {
	tests := []struct {
		name  string
		start Stack
		op    func(s *Stack)
		want  Stack
	}{
		{"push", Stack{2, 3}, func(s *Stack) { s.PushTop(1) }, Stack{1, 2, 3}},
		{"swap", Stack{1, 2, 3}, func(s *Stack) { s.Swap() }, Stack{2, 1, 3}},
		{"swap single no-op", Stack{1}, func(s *Stack) { s.Swap() }, Stack{1}},
		{"rotate", Stack{1, 2, 3}, func(s *Stack) { s.Rotate() }, Stack{2, 3, 1}},
		{"reverse rotate", Stack{1, 2, 3}, func(s *Stack) { s.ReverseRotate() }, Stack{3, 1, 2}},
		{"pop", Stack{1, 2, 3}, func(s *Stack) { s.PopTop() }, Stack{2, 3}},
		{"pop empty no-op", Stack{}, func(s *Stack) { s.PopTop() }, Stack{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.start
			tt.op(&s)
			if !reflect.DeepEqual(s, tt.want) {
				t.Errorf("got %v, want %v", s, tt.want)
			}
		})
	}
}

func TestPushTo(t *testing.T) {
	from, to := Stack{1, 2}, Stack{5}
	from.PushTo(&to)
	if !reflect.DeepEqual(from, Stack{2}) || !reflect.DeepEqual(to, Stack{1, 5}) {
		t.Errorf("got from=%v to=%v, want from=[2] to=[1 5]", from, to)
	}
}
