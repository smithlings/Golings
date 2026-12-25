package limits

import "testing"

func TestLoad(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		want    Limits
		wantErr bool
	}{
		{"defaults", map[string]string{}, Limits{DefaultPerMinute, DefaultTries}, false},
		{"mails", map[string]string{"MAILS_PER_MINUTE": "100"}, Limits{100, DefaultTries}, false},
		{"both", map[string]string{"MAILS_PER_MINUTE": "2", "TRIES": "500"}, Limits{2, 500}, false},
		{"tries only", map[string]string{"TRIES": "7"}, Limits{DefaultPerMinute, 7}, false},
		{"max", map[string]string{"MAILS_PER_MINUTE": "200"}, Limits{200, DefaultTries}, false},
		{"too many", map[string]string{"MAILS_PER_MINUTE": "201"}, Limits{}, true},
		{"not a number", map[string]string{"MAILS_PER_MINUTE": "many"}, Limits{}, true},
		{"zero tries", map[string]string{"TRIES": "0"}, Limits{}, true},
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
