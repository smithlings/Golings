package tillkeys

import "testing"

// press presses keys at one till.
func press(t *testing.T, till *Till, labels ...string) {
	t.Helper()
	for _, label := range labels {
		found := false
		for _, key := range Keys {
			if key.Label == label {
				key.Press(till)
				found = true
			}
		}
		if !found {
			t.Fatalf("no key has the label %q", label)
		}
	}
}

func TestTwoTills(t *testing.T) {
	Counter = Till{}
	var garden Till
	for _, step := range []struct {
		till            *Till
		where, label    string
		counter, garden string
	}{
		{&Counter, "at the counter", "coffee", "2.80", "0.00"},
		{&garden, "in the garden", "cake", "2.80", "3.50"},
		{&garden, "in the garden", "cake", "2.80", "7.00"},
		{&garden, "in the garden", "void", "2.80", "3.50"},
		{&Counter, "at the counter", "cake", "6.30", "3.50"},
		{&garden, "in the garden", "coffee", "6.30", "6.30"},
		{&Counter, "at the counter", "void", "2.80", "6.30"},
		{&garden, "in the garden", "clear", "2.80", "0.00"},
		{&Counter, "at the counter", "clear", "0.00", "0.00"},
	} {
		press(t, step.till, step.label)
		if a, b := Counter.Total(), garden.Total(); a != step.counter || b != step.garden {
			t.Fatalf("after the key %q %s: the counter has %s and the garden %s, want %s and %s", step.label, step.where, a, b, step.counter, step.garden)
		}
	}
}

func TestKeys(t *testing.T) {
	for _, tt := range []struct {
		labels []string
		want   string
	}{
		{[]string{"coffee"}, "2.80"},
		{[]string{"cake"}, "3.50"},
		{[]string{"coffee", "cake", "coffee"}, "9.10"},
		{[]string{"coffee", "cake", "void"}, "2.80"},
		{[]string{"coffee", "clear", "cake"}, "3.50"},
		{[]string{"void", "clear", "void"}, "0.00"},
	} {
		var till Till
		press(t, &till, tt.labels...)
		if got := till.Total(); got != tt.want {
			t.Errorf("after the keys %q the total is %s, want %s", tt.labels, got, tt.want)
		}
	}
}

func TestDisplay(t *testing.T) {
	var counter, garden Till
	atCounter, inGarden := Display(&counter), Display(&garden)
	for _, step := range []struct{ label, want string }{
		{"coffee", "2.80"}, {"cake", "6.30"}, {"void", "2.80"}, {"clear", "0.00"}, {"cake", "3.50"},
	} {
		press(t, &counter, step.label)
		if first, second := atCounter(), atCounter(); first != step.want || second != step.want {
			t.Fatalf("after the key %q at the counter the display there says %s, and then %s, want %s", step.label, first, second, step.want)
		}
		if got := inGarden(); got != "0.00" {
			t.Errorf("after the key %q at the counter the display in the garden says %s, want 0.00", step.label, got)
		}
	}
}
