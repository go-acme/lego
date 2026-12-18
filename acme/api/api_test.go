package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_getDelay(t *testing.T) {
	for attempt := 1; attempt <= 20; attempt++ {
		delay := getDelay(nil, attempt)

		t.Logf("Attempt #%d: Delay: %s", attempt, delay)

		assert.InDelta(t, 250*time.Millisecond, delay, float64(50*time.Millisecond*time.Duration(attempt)))
	}

	assert.InDelta(t, 250*time.Millisecond, getDelay(nil, 1), float64(50*time.Millisecond))
	assert.InDelta(t, 250*time.Millisecond, getDelay(nil, 20), float64(1*time.Second))
}
