package kotlin

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlankBlockCommentsLexicalSafety(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		want    string
		changed bool
	}{
		{
			name:    "no block comment",
			src:     "val x = a / b\n",
			changed: false,
		},
		{
			name:    "block comment in regular string is untouched",
			src:     `val s = "hello \" /* keep */ world"` + "\n",
			changed: false,
		},
		{
			name:    "block comment in raw string is untouched",
			src:     "val s = \"\"\"/* keep */\n\"\"\"\n",
			changed: false,
		},
		{
			name:    "raw string with more than three closing quotes followed by comment",
			src:     "val s = \"\"\"a\"\"\"\" /* blank */\n",
			want:    "val s = \"\"\"a\"\"\"\"            \n",
			changed: true,
		},
		{
			name:    "raw string with embedded two quotes does not close early",
			src:     "val s = \"\"\"a\"\"/* keep */\"\"\"\n",
			changed: false,
		},
		{
			name:    "string template blanks code comment and preserves surrounding string",
			src:     `val s = "/* keep1 */${ run { /* blank */ 1 } }/* keep2 */"` + "\n",
			want:    `val s = "/* keep1 */${ run {             1 } }/* keep2 */"` + "\n",
			changed: true,
		},
		{
			name:    "raw string template preserves text after closing brace",
			src:     "val s = \"\"\"${ /* blank */ 1 } /* keep */\"\"\" /* blank2 */\n",
			want:    "val s = \"\"\"${             1 } /* keep */\"\"\"             \n",
			changed: true,
		},
		{
			name:    "nested string templates preserve inner string text",
			src:     `val s = "${ "${ "/* keep */" }" }/* keep2 */"` + "\n",
			changed: false,
		},
		{
			name:    "escaped dollar brace in regular string is not a template",
			src:     `val s = "\${ /* keep */ }"` + "\n",
			changed: false,
		},
		{
			name:    "line comment containing block comment markers is untouched",
			src:     "// /* keep */\nval x = 1\n",
			changed: false,
		},
		{
			name:    "backtick identifier containing block comment markers is untouched",
			src:     "fun `/* keep */`() = 1\n",
			changed: false,
		},
		{
			name:    "char literal containing quote escape does not hide following comment",
			src:     "val c = '\\'' /* blank */\n",
			want:    "val c = '\\''            \n",
			changed: true,
		},
		{
			name:    "unclosed block comment is untouched",
			src:     "val x = 1 /* unclosed\n",
			changed: false,
		},
		{
			name:    "slash star slash is unclosed and untouched",
			src:     "val x = 1 /*/",
			changed: false,
		},
		{
			name:    "empty block comment is blanked",
			src:     "/**/val x = 1\n",
			want:    "    val x = 1\n",
			changed: true,
		},
		{
			name:    "nested block comments are blanked preserving newlines",
			src:     "/* a /* b\n*/ c */\nval x = 1\n",
			want:    "         \n       \nval x = 1\n",
			changed: true,
		},
		{
			name:    "CRLF line breaks inside multiline comment are preserved",
			src:     "/* a\r\nb */\r\nval x = 1\r\n",
			want:    "    \r\n    \r\nval x = 1\r\n",
			changed: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := []byte(tc.src)
			got, ok := blankBlockComments(orig)
			assert.Equal(t, tc.changed, ok)
			assert.Equal(t, tc.src, string(orig), "input slice must never be mutated")
			if !tc.changed {
				assert.Nil(t, got)
				return
			}
			assert.Equal(t, tc.want, string(got))
			assert.Len(t, got, len(tc.src), "byte length must stay identical")
		})
	}
}

func TestBlankBlockCommentsDeeplyNestedTemplatesStayIterative(t *testing.T) {
	const depth = 20000
	src := strings.Repeat(`"${`, depth) + "/* inner */ 1" + strings.Repeat(`}"`, depth)
	got, ok := blankBlockComments([]byte(src))
	require.True(t, ok)
	assert.Len(t, got, len(src))
	want := strings.Repeat(`"${`, depth) + "            1" + strings.Repeat(`}"`, depth)
	assert.Equal(t, want, string(got))
}
