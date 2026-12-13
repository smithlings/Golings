package testify

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseLine(t *testing.T) {
	line, err := ParseLine("widget x2 @ 2100")
	assert.NoError(t, err)
	assert.Equal(t, "widget", line.Item)
	assert.Equal(t, line.TotalCents(), 4200)
}

func TestParseLineRejectsZero(t *testing.T) {
	_, err := ParseLine("widget x0 @ 2100")
	assert.Equal(t, ErrBadLine, err)
}
