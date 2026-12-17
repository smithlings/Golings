package hooks

import "testing"

func TestShutdownHooks(t *testing.T) {
	services := []string{"api", "worker", "cron"}
	hooks := ShutdownHooks(services)
	if len(hooks) != len(services) {
		t.Fatalf("got %d hooks, want %d", len(hooks), len(services))
	}
	for i, hook := range hooks {
		want := "stopping " + services[i]
		if got := hook(); got != want {
			t.Errorf("hook %d says %q, want %q: the per-iteration copy covers only variables the for statement declares; current is declared before the loop, so every closure shares it", i, got, want)
		}
	}
}

func TestAddresses(t *testing.T) {
	ports := []int{80, 443}
	ptrs := Addresses(ports)
	if *ptrs[0] != 80 || *ptrs[1] != 443 {
		t.Errorf("Addresses = %d, %d; want 80, 443", *ptrs[0], *ptrs[1])
	}
}
