// Wrong: both tests lost their assertions.

package testify

import "testing"

func TestParseLine(t *testing.T) {}

func TestParseLineRejectsZero(t *testing.T) {}
