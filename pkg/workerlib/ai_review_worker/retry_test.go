package ai_review_worker

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultRetryPolicy_NextBackoff(t *testing.T) {
	p := DefaultRetryPolicy{}

	require.Equal(t, 30*time.Second, p.NextBackoff(0))
	require.Equal(t, 30*time.Second, p.NextBackoff(1))
	require.Equal(t, 2*time.Minute, p.NextBackoff(2))
	require.Equal(t, 2*time.Minute, p.NextBackoff(99))
}

func TestDefaultRetryPolicy_IsDeadLetter(t *testing.T) {
	p := DefaultRetryPolicy{}

	require.False(t, p.IsDeadLetter(1))
	require.False(t, p.IsDeadLetter(2))
	require.True(t, p.IsDeadLetter(3))
}

func TestDefaultRetryPolicy_ShouldRetry(t *testing.T) {
	p := DefaultRetryPolicy{}

	require.True(t, p.ShouldRetry(errors.New("x")))
	require.False(t, p.ShouldRetry(nil))
}
