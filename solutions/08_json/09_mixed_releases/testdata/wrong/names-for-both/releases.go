// Wrong: both types have a name, and the task asks for one without.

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
