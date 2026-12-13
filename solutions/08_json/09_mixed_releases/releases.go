// Mixed: JSON decoding, nested types, maps, strings and returning errors.
//
// A release API returns an array like this (the test has the full input):
//
//	[{"tag_name": "v1.2.0", "draft": false,
//	  "assets": [{"name": "app_linux.tar.gz", "download_count": 120}]}]
//
// TODO: implement Downloads so that it
//  1. decodes the array from r (define the structs you need, with tags)
//  2. skips draft releases
//  3. adds up download_count per tag, counting only assets whose name ends
//     in ".tar.gz", because checksum and signature files are not downloads
//  4. returns an error and no partial result when the JSON is malformed or
//     a field has the wrong type
package releases

import (
	"encoding/json"
	"io"
	"strings"
)

type asset struct {
	Name          string `json:"name"`
	DownloadCount int    `json:"download_count"`
}

type release struct {
	TagName string  `json:"tag_name"`
	Draft   bool    `json:"draft"`
	Assets  []asset `json:"assets"`
}

func Downloads(r io.Reader) (map[string]int, error) {
	var releases []release
	if err := json.NewDecoder(r).Decode(&releases); err != nil {
		return nil, err
	}
	totals := make(map[string]int)
	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		for _, a := range rel.Assets {
			if strings.HasSuffix(a.Name, ".tar.gz") {
				totals[rel.TagName] += a.DownloadCount
			}
		}
	}
	return totals, nil
}
