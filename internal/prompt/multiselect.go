package prompt

import (
	"io"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// huhWrapBreakpoints matches huh's internal wrap() breakpoints so height
// calculations agree with MultiSelect.titleView and descriptionView.
const huhWrapBreakpoints = ",.-; "

var _ huh.Field = (*sizedMultiSelect[string])(nil)

// sizedMultiSelect wraps *huh.MultiSelect[T] to work around two sizing bugs in
// charm.land/huh/v2 v2.0.3:
//  1. With height <= 0, updateViewportSize subtracts header height from the
//     option count, hiding bottom options and the cursor.
//  2. renderOption does not wrap option labels, so viewport.SetWidth clips
//     long descriptions before Base.Width wraps a 2-cell orphan stub.
type sizedMultiSelect[T comparable] struct {
	*huh.MultiSelect[T]
	title       string
	description string
	optionKeys  []string
	baseTheme   huh.Theme
	width       int
	focused     bool
	hasDarkBg   bool
	accessible  bool
}

func newSizedMultiSelect[T comparable](
	title, description string,
	opts []huh.Option[T],
) *sizedMultiSelect[T] {
	keys := make([]string, len(opts))
	for i, o := range opts {
		keys[i] = o.Key
	}
	ms := huh.NewMultiSelect[T]().
		Title(title).
		Description(description).
		Options(opts...)
	s := &sizedMultiSelect[T]{
		MultiSelect: ms,
		title:       title,
		description: description,
		optionKeys:  keys,
	}
	ms.WithTheme(huh.ThemeFunc(s.theme))
	ms.Height(s.naturalHeight())
	return s
}

func (s *sizedMultiSelect[T]) theme(isDark bool) *huh.Styles {
	base := s.baseTheme
	if base == nil {
		base = huh.ThemeFunc(huh.ThemeCharm)
	}
	styles := *base.Theme(isDark)
	if !s.accessible && s.width > 0 {
		applyOptionWrap(&styles.Focused, s.width)
		applyOptionWrap(&styles.Blurred, s.width)
	}
	return &styles
}

func applyOptionWrap(fs *huh.FieldStyles, width int) {
	baseFrame := fs.Base.GetHorizontalFrameSize()
	selectorW := lipgloss.Width(fs.MultiSelectSelector.String())
	selW := max(1, width-baseFrame-selectorW-lipgloss.Width(fs.SelectedPrefix.String()))
	unselW := max(1, width-baseFrame-selectorW-lipgloss.Width(fs.UnselectedPrefix.String()))
	fs.SelectedOption = fs.SelectedOption.Width(selW)
	fs.UnselectedOption = fs.UnselectedOption.Width(unselW)
}

func (s *sizedMultiSelect[T]) fieldStyles() *huh.FieldStyles {
	styles := s.theme(s.hasDarkBg)
	if s.focused {
		return &styles.Focused
	}
	return &styles.Blurred
}

func (s *sizedMultiSelect[T]) naturalHeight() int {
	fs := s.fieldStyles()
	maxWidth := s.width - fs.Base.GetHorizontalFrameSize()

	height := 0
	if s.title != "" {
		title := fs.Title.Render(lipgloss.Wrap(s.title, maxWidth, huhWrapBreakpoints))
		if s.Error() != nil {
			title += fs.ErrorIndicator.String()
		}
		height += lipgloss.Height(title)
	}
	if s.description != "" {
		desc := fs.Description.Render(lipgloss.Wrap(s.description, maxWidth, huhWrapBreakpoints))
		height += lipgloss.Height(desc)
	}
	for _, key := range s.optionKeys {
		height += max(
			lipgloss.Height(fs.SelectedOption.Render(key)),
			lipgloss.Height(fs.UnselectedOption.Render(key)),
		)
	}
	return height
}

func (s *sizedMultiSelect[T]) Focus() tea.Cmd {
	s.focused = true
	return s.MultiSelect.Focus()
}

func (s *sizedMultiSelect[T]) Blur() tea.Cmd {
	s.focused = false
	return s.MultiSelect.Blur()
}

func (s *sizedMultiSelect[T]) Update(msg tea.Msg) (huh.Model, tea.Cmd) {
	if bg, ok := msg.(tea.BackgroundColorMsg); ok {
		s.hasDarkBg = bg.IsDark()
	}
	_, cmd := s.MultiSelect.Update(msg)
	return s, cmd
}

func (s *sizedMultiSelect[T]) RunAccessible(w io.Writer, r io.Reader) error {
	s.accessible = true
	defer func() { s.accessible = false }()
	return s.MultiSelect.RunAccessible(w, r)
}

func (s *sizedMultiSelect[T]) WithTheme(t huh.Theme) huh.Field {
	if t != nil {
		s.baseTheme = t
		s.Height(s.naturalHeight())
	}
	return s
}

func (s *sizedMultiSelect[T]) WithKeyMap(k *huh.KeyMap) huh.Field {
	s.MultiSelect.WithKeyMap(k)
	return s
}

func (s *sizedMultiSelect[T]) WithWidth(w int) huh.Field {
	s.width = w
	s.MultiSelect.WithWidth(w)
	s.Height(s.naturalHeight())
	return s
}

func (s *sizedMultiSelect[T]) WithHeight(h int) huh.Field {
	s.MultiSelect.WithHeight(h)
	return s
}

func (s *sizedMultiSelect[T]) WithPosition(p huh.FieldPosition) huh.Field {
	s.MultiSelect.WithPosition(p)
	return s
}
