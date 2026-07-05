package common

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCaptureResponseBodyStoresRawAndKeepsBodyReadable(t *testing.T) {
	resp := &http.Response{Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}
	var raw string

	captured, err := CaptureResponseBody(resp, &raw)

	require.NoError(t, err)
	require.Same(t, resp, captured)
	require.Equal(t, `{"ok":true}`, raw)
	body, err := io.ReadAll(captured.Body)
	require.NoError(t, err)
	require.Equal(t, `{"ok":true}`, string(body))
}

func TestCaptureResponseBodyNilSafe(t *testing.T) {
	var raw string
	resp, err := CaptureResponseBody(nil, &raw)
	require.NoError(t, err)
	require.Nil(t, resp)
	require.Empty(t, raw)

	resp, err = CaptureResponseBody(&http.Response{}, &raw)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Empty(t, raw)
}
