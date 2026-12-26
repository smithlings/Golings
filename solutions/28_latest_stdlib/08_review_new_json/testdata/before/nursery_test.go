package nursery

import "testing"

func TestList(t *testing.T) {
	got, err := List([]Plant{
		{Name: "Olive tree", Latin: "Olea europaea", Cents: 8900, Pots: []string{"30 cm", "50 cm"}, Left: 7},
	})
	want := `[{"name":"Olive tree","latin":"Olea europaea","cents":8900,"pots":["30 cm","50 cm"],"left":7}]`
	if string(got) != want || err != nil {
		t.Errorf("List = %s, %v\nwant %s", got, err, want)
	}
}

func TestReadOrder(t *testing.T) {
	for data, want := range map[string]Order{
		`{"plant":"Ivy","count":40}`: {"Ivy", 40},
		`{"plant":"Ivy"}`:            {"Ivy", 1},
	} {
		if got, err := ReadOrder([]byte(data)); got != want || err != nil {
			t.Errorf("ReadOrder(%s) = %v, %v, want %v", data, got, err, want)
		}
	}
	if _, err := ReadOrder([]byte(`{"count":40}`)); err == nil {
		t.Error("an order without a plant was taken")
	}
}
