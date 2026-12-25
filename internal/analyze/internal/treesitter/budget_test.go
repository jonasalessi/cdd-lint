package treesitter

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	ts "github.com/tree-sitter/go-tree-sitter"
	tsbind "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
)

// TestBudget derives the parse timeout from the caller's deadline (TC-R4).
func TestBudget(t *testing.T) {
	require.Equal(t, ParseBudget, Budget(context.Background()))

	short, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	left := Budget(short)
	require.Positive(t, left)
	require.Less(t, left, ParseBudget)

	past, cancelPast := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelPast()
	require.Equal(t, time.Microsecond, Budget(past))

	long, cancelLong := context.WithTimeout(context.Background(), time.Hour)
	defer cancelLong()
	require.Equal(t, ParseBudget, Budget(long))
}

// TestTimeoutMicros never hands the parser a zero or negative timeout,
// which would mean "no limit at all".
func TestTimeoutMicros(t *testing.T) {
	require.Equal(t, uint64(1), TimeoutMicros(0))
	require.Equal(t, uint64(1), TimeoutMicros(-time.Second))
	require.Equal(t, uint64(ParseBudget.Microseconds()), TimeoutMicros(ParseBudget))
}

func newParser(t *testing.T) *ts.Parser {
	t.Helper()
	p := ts.NewParser()
	t.Cleanup(p.Close)
	require.NoError(t, p.SetLanguage(ts.NewLanguage(tsbind.LanguageTypescript())))
	return p
}

func TestParse(t *testing.T) {
	tree, err := Parse(context.Background(), newParser(t), []byte("class A {}\n"))
	require.NoError(t, err)
	defer tree.Close()
	require.False(t, tree.RootNode().HasError())
}

func TestReparse(t *testing.T) {
	p := newParser(t)
	src := []byte("class A { x = 1 }\n")
	first, err := Parse(context.Background(), p, src)
	require.NoError(t, err)
	defer first.Close()

	src[14] = '2'
	first.Edit(&ts.InputEdit{
		StartByte:      14,
		OldEndByte:     15,
		NewEndByte:     15,
		StartPosition:  ts.Point{Row: 0, Column: 14},
		OldEndPosition: ts.Point{Row: 0, Column: 15},
		NewEndPosition: ts.Point{Row: 0, Column: 15},
	})
	next, err := Reparse(context.Background(), p, src, first)
	require.NoError(t, err)
	defer next.Close()
	require.False(t, next.RootNode().HasError())
}

func TestParseCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tree, err := Parse(ctx, newParser(t), []byte("class A {}\n"))
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, tree)
}

// TestParseOutOfTime hands the parser a deadline it cannot meet on a large
// file and checks it gives up with an error instead of a tree, and that the
// parser is usable afterwards.
func TestParseOutOfTime(t *testing.T) {
	p := newParser(t)
	src := []byte(strings.Repeat("function f(a: number) { return a > 1 && a < 3 ? a : 0; }\n", 20000))
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Nanosecond))
	defer cancel()
	tree, err := Parse(ctx, p, src)
	require.Error(t, err)
	require.Nil(t, tree)

	tree, err = Parse(context.Background(), p, []byte("class A {}\n"))
	require.NoError(t, err)
	tree.Close()
}

// parseCaller is a caller whose deadline is a millisecond away. Its Err is
// nil when the parse starts and errAfterStart from then on, which stands for
// a caller whose context ends while the parser runs.
type parseCaller struct {
	context.Context
	deadline      time.Time
	errAfterStart error
	started       bool
}

func newParseCaller(errAfterStart error) *parseCaller {
	return &parseCaller{
		Context:       context.Background(),
		deadline:      time.Now().Add(time.Millisecond),
		errAfterStart: errAfterStart,
	}
}

func (c *parseCaller) Deadline() (time.Time, bool) { return c.deadline, true }

func (c *parseCaller) Err() error {
	if !c.started {
		c.started = true
		return nil
	}
	return c.errAfterStart
}

// TestParseCutShortByTheCaller gives up on a file the caller's deadline cuts
// short, resets the parser for the next file, and reports why the run
// stopped: the context's own error once it has one, else the deadline.
func TestParseCutShortByTheCaller(t *testing.T) {
	tests := map[string]struct {
		errAfterStart error
		want          error
	}{
		"the deadline passes before the context's timer fires": {want: context.DeadlineExceeded},
		"the caller cancels while the parser runs": {
			errAfterStart: context.Canceled,
			want:          context.Canceled,
		},
	}
	src := []byte(strings.Repeat("function f(a: number) { return a > 1 && a < 3 ? a : 0; }\n", 20000))
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			p := newParser(t)

			tree, err := Parse(newParseCaller(tt.errAfterStart), p, src)

			require.ErrorIs(t, err, tt.want)
			require.Nil(t, tree)
			tree, err = Parse(context.Background(), p, []byte("class A {}\n"))
			require.NoError(t, err)
			tree.Close()
		})
	}
}

// TestParseStoppedByTheDeadlineEndsTheRun treats a parse that ran out of a
// budget the deadline cut short as the end of the run, even before the
// context reports it, so the run reports what it measured.
func TestParseStoppedByTheDeadlineEndsTheRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	require.ErrorIs(t, parseStopped(ctx, time.Millisecond), context.DeadlineExceeded)
}

// TestParseStoppedByItsOwnBudgetFails keeps a file that outlasts the whole
// parse budget an error of that file.
func TestParseStoppedByItsOwnBudgetFails(t *testing.T) {
	err := parseStopped(context.Background(), ParseBudget)
	require.Error(t, err)
	require.NotErrorIs(t, err, context.DeadlineExceeded)
}
