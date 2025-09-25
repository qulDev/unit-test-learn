package matutils

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping test on Windows")
	}

	actual := Add(2, 3)
	expected := 5

	assert.Equal(t, expected, actual, "they should be equal")
}
