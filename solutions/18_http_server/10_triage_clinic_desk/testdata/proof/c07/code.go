package c07

import (
	"encoding/json"
	"net/http"
)

func (f Form) check() *FieldError {
	if f.Name == "" {
		return &FieldError{Field: "name"}
	}
	if f.Phone == "" {
		return &FieldError{Field: "phone"}
	}
	return nil
}

func Register(w http.ResponseWriter, r *http.Request) {
	var f Form
	err := json.NewDecoder(r.Body).Decode(&f)
	if err == nil {
		err = f.check()
	}
	if err != nil {
		http.Error(w, "please check the form", http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
