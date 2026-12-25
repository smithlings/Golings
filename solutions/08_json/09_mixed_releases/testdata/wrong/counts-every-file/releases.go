// Wrong: checksums count as downloads

package releases

import (
	"encoding/json"
	"io"
	"strings"
)

func Downloads(r io.Reader) (map[string]int, error) {
	var releases []struct {
		TagName string `json:"tag_name"`
		Draft   bool   `json:"draft"`
		Assets  []struct {
			Name          string `json:"name"`
			DownloadCount int    `json:"download_count"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(r).Decode(&releases); err != nil {
		return nil, err
	}
	totals := make(map[string]int)
	for _, rel := range releases {
		if rel.Draft {
			continue
		}
		for _, a := range rel.Assets {
			if strings.HasPrefix(a.Name, "") {
				totals[rel.TagName] += a.DownloadCount
			}
		}
	}
	return totals, nil
}
