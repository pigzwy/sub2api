package repository

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestTrimModerationSearchRunesPreservesValidUTF8(t *testing.T) {
	longChinese := strings.Repeat("账户名称", 40) // 160 runes, 480 bytes
	trimmed := trimModerationSearchRunes(longChinese, 100)
	require.True(t, utf8.ValidString(trimmed), "truncating multi-byte search must never split UTF-8 sequences")
	require.Equal(t, 100, utf8.RuneCountInString(trimmed))

	short := "Claude-账户"
	require.Equal(t, short, trimModerationSearchRunes(short, 100))
}

func TestEscapeModerationLikePattern(t *testing.T) {
	require.Equal(t, `a\%b\_c\\d`, escapeModerationLikePattern(`a%b_c\d`))
}
