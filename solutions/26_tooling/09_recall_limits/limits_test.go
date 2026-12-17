package limits

import "testing"

func TestLoad(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		want    Limits
		wantErr bool
	}{
		{"defaults", map[string]string{}, Limits{DefaultWorkers, DefaultDepth}, false},
		{"workers", map[string]string{"WORKERS": "16"}, Limits{16, DefaultDepth}, false},
		{"both", map[string]string{"WORKERS": "2", "QUEUE_DEPTH": "500"}, Limits{2, 500}, false},
		{"depth only", map[string]string{"QUEUE_DEPTH": "7"}, Limits{DefaultWorkers, 7}, false},
		{"max", map[string]string{"WORKERS": "64"}, Limits{64, DefaultDepth}, false},
		{"too many", map[string]string{"WORKERS": "65"}, Limits{}, true},
		{"not a number", map[string]string{"WORKERS": "many"}, Limits{}, true},
		{"zero depth", map[string]string{"QUEUE_DEPTH": "0"}, Limits{}, true},
	}
	for _, c := range cases {
		got, err := Load(c.env)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: Load(%v) error = %v, want error: %v", c.name, c.env, err, c.wantErr)
			continue
		}
		if !c.wantErr && got != c.want {
			t.Errorf("%s: Load(%v) = %+v, want %+v", c.name, c.env, got, c.want)
		}
	}
}
