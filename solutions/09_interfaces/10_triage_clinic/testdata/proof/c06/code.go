package c06

import (
	"encoding/json"
	"fmt"
	"io"
)

func ReadResults(r io.Reader) ([]Result, error) {
	var results []Result
	dec := json.NewDecoder(r)
	for {
		var result Result
		err := dec.Decode(&result)
		if err == io.EOF {
			return results, nil
		}
		if err != nil {
			return nil, fmt.Errorf("result %d: %w", len(results)+1, err)
		}
		results = append(results, result)
	}
}

type Result struct {
	Patient string `json:"patient"`
	Value   int    `json:"value"`
}
