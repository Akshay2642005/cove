package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJsonEncodeDecode(t *testing.T) {
	b, err := JsonEncode(map[string]int{"a": 1})
	require.NoError(t, err)
	var out map[string]int
	require.NoError(t, JsonDecode(b, &out))
	assert.Equal(t, 1, out["a"])
}

func TestStrPtrAndIntPtr(t *testing.T) {
	sp := StrPtr("hello")
	require.NotNil(t, sp)
	assert.Equal(t, "hello", *sp)
	ip := IntPtr(42)
	require.NotNil(t, ip)
	assert.Equal(t, 42, *ip)
}

func TestIsEmptyString(t *testing.T) {
	assert.True(t, IsEmptyString(""))
	assert.False(t, IsEmptyString("x"))
}
