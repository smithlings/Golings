// Package interfaces holds the interfaces.
package interfaces

import "github.com/acme/semver/models"

// Comparer compares versions.
type Comparer interface {
	Compare(a, b models.Version) int
}
