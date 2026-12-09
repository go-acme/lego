package configuration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVerify(t *testing.T) {
	files := []string{
		"./testdata/reference.yml",
		"./testdata/simple.yml",
	}

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			t.Parallel()

			err := Verify(filepath.FromSlash(file))
			assert.NoError(t, err)
		})
	}
}
