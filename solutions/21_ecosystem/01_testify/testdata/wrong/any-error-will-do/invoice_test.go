// Wrong: asks for some error instead of ErrBadLine.

package testify

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLine(t *testing.T) {
	line, err := ParseLine("widget x2 @ 2100")
	require.NoError(t, err)
	assert.Equal(t, "widget", line.Item)
	assert.Equal(t, int64(4200), line.TotalCents())
}

func TestParseLineRejectsZero(t *testing.T) {
	_, err := ParseLine("widget x0 @ 2100")
	assert.Error(t, err)
}
