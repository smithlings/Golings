// I AM NOT DONE

// Mixed: JSON decoding, nested types, maps, strings and returning errors.
//
// A release API returns an array like this (the test has the full input):
//
//	[{"tag_name": "v1.2.0", "draft": false,
//	  "assets": [{"name": "app_linux.tar.gz", "download_count": 120}]}]
//
// Done when: Downloads decodes the array from r and returns the total
// download_count per tag, skipping draft releases and counting only assets
// whose name ends in ".tar.gz" (checksum and signature files are not
// downloads). Malformed JSON, or a field of the wrong type, gives an error
// and no partial result.
package releases

import "io"

func Downloads(r io.Reader) (map[string]int, error) {
	return nil, nil
}
