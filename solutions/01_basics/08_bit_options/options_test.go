package bitoptions

import "testing"

var names = []string{"Compress", "Encrypt", "Verify", "Notify"}
var options = []Options{Compress, Encrypt, Verify, Notify}

// Two options with the same number are one option with two names.
func TestFourDifferentOptions(t *testing.T) {
	for i, a := range options {
		for j, b := range options[:i] {
			if a == b {
				t.Errorf("%s and %s are both %d (%04b), so nobody can tell which of the two is on", names[j], names[i], a, a)
			}
		}
	}
}

func TestOneAtATime(t *testing.T) {
	for i, on := range options {
		name := names[i]
		only := With(0, on)
		for j, other := range options {
			if got := Has(only, other); got != (i == j) {
				t.Errorf("only %s is on, and Has says %t for %s", name, got, names[j])
			}
		}
		if got := With(only, on); got != only {
			t.Errorf("turning %s on twice gives %04b, want %04b as after the first time", name, got, only)
		}
		if got := Without(only, on); got != 0 {
			t.Errorf("turning %s off again gives %04b, want 0000", name, got)
		}
		if got := Without(Without(only, on), on); got != 0 {
			t.Errorf("turning %s off twice gives %04b, want 0000", name, got)
		}
	}
}

func TestSeveral(t *testing.T) {
	safe := With(With(0, Encrypt), Verify)
	if !Has(safe, Encrypt) || !Has(safe, Verify) || !Has(safe, With(Encrypt, Verify)) {
		t.Errorf("Encrypt and Verify are on (%04b), and Has does not see both", safe)
	}
	if Has(safe, With(Encrypt, Notify)) {
		t.Error("Has says that Encrypt and Notify are both on, but Notify is off")
	}
	if got := Without(safe, With(Encrypt, Compress)); !Has(got, Verify) || Has(got, Encrypt) || Has(got, Compress) {
		t.Errorf("turning Encrypt and Compress off in %04b gives %04b, want only Verify left", safe, got)
	}
}
