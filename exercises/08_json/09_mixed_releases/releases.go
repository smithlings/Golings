// I AM NOT DONE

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

import "io"

func Downloads(r io.Reader) (map[string]int, error) {
	return nil, nil
}
