// I AM NOT DONE

// Mixed: JSON decoding, nested types, maps, strings and returning errors.
//
// A release API returns an array like this (the test has the full input):
//
//	[{"tag_name": "v1.2.0", "draft": false,
//	  "assets": [{"name": "app_linux.tar.gz", "download_count": 120}]}]
//
// A struct type that only one place needs can do without a name. Once a second place
// needs it, give it one.
//
//	var page struct {
//		Total int `json:"total"`
//	}
//
// A list of them is []struct { ... }. strings.HasSuffix(name, ".gz") reports whether a text
// ends in ".gz".
//
// Implement Downloads. Nothing else needs the types for this JSON, so write at least
// one of them without a name. A test reads your source for that.
//
// Done when:
//
//   - Downloads decodes the array from r and returns the total download_count
//     per tag.
//   - It skips draft releases.
//   - It counts only assets whose name ends in ".tar.gz". Checksum and
//     signature files are not downloads.
//   - Malformed JSON, or a field of the wrong type, gives an error and no
//     partial result.
package releases

import "io"

func Downloads(r io.Reader) (map[string]int, error) {
	return nil, nil
}
