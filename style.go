package log

import (
	"log/slog"
	"maps"
)

// Style holds immutable decoration settings for log output.
// Use [NewStyle] or [DefaultStyle] for the default appearance, and [Style.With]
// to derive a style without modifying the original.
//
// The zero value adds no decoration and uses an empty attribute separator.
// Style does not enable or disable built-in output. Literal style text is
// written verbatim and should contain only trusted text.
type Style struct {
	time    TimeStyle
	level   map[slog.Level]LevelStyle
	source  SourceStyle
	label   LabelStyle
	message MessageStyle
	attr    AttrStyle
}

// NewStyle returns [DefaultStyle] with opts applied in order.
// Zero-valued options are ignored.
func NewStyle(opts ...StyleOption) *Style {
	style := DefaultStyle()
	for _, opt := range opts {
		if opt.apply != nil {
			opt.apply(style)
		}
	}
	return style
}

// DefaultStyle returns a new style with bold timestamps, DBG, INF, WRN, and ERR
// level labels, angle brackets around source locations, and "=" between attribute
// keys and values. Its ANSI styling is used only for terminal output.
func DefaultStyle() *Style {
	affixColor := NewColor(CodeFgHiBlack)
	return &Style{
		time: TimeStyle{
			Color: NewColor(CodeBold),
		},
		level: map[slog.Level]LevelStyle{
			slog.LevelDebug: {
				Color: NewColor(38, 2, 95, 95, 255, CodeBold),
				Text:  "DBG",
			},
			slog.LevelInfo: {
				Color: NewColor(38, 2, 95, 255, 215, CodeBold),
				Text:  "INF",
			},
			slog.LevelWarn: {
				Color: NewColor(38, 2, 215, 255, 135, CodeBold),
				Text:  "WRN",
			},
			slog.LevelError: {
				Color: NewColor(38, 2, 255, 95, 135, CodeBold),
				Text:  "ERR",
			},
		},
		source: SourceStyle{
			Color: NewColor(CodeFgHiBlack, CodeUnderline),
			Prefix: AffixStyle{
				Color: affixColor,
				Text:  "<",
			},
			Suffix: AffixStyle{
				Color: affixColor,
				Text:  ">",
			},
		},
		label: LabelStyle{
			Color: NewColor(CodeFgHiBlack, CodeBold),
		},
		attr: AttrStyle{
			KeyColor:  NewColor(CodeFgHiBlack),
			Separator: "=",
		},
	}
}

// With returns an independent copy of the style with opts applied in order.
// It also works on a zero-valued Style. Zero-valued options are ignored.
func (o *Style) With(opts ...StyleOption) *Style {
	style := *o
	style.level = maps.Clone(o.level)
	if style.level == nil {
		style.level = make(map[slog.Level]LevelStyle)
	}
	for _, opt := range opts {
		if opt.apply != nil {
			opt.apply(&style)
		}
	}
	return &style
}

// TimeStyle decorates the built-in timestamp.
// Prefix and Suffix surround the timestamp; Color applies to the timestamp itself.
// A nil Color adds no color. The layout is set by [WithTimeLayout].
type TimeStyle struct {
	Color  *Color
	Prefix AffixStyle
	Suffix AffixStyle
}

// LevelStyle decorates a built-in log level.
// Empty Text uses [slog.Level.String]. Color applies to the text and padding.
// Width sets the minimum text width, excluding affixes, without truncation.
// Padding is centered with any extra column on the right; non-positive Width adds none.
type LevelStyle struct {
	Color  *Color
	Prefix AffixStyle
	Suffix AffixStyle
	Text   string
	Width  int
}

// SourceStyle decorates the built-in source location.
// Prefix and Suffix surround the location; Color applies to the location itself.
// A nil Color adds no color. Source selection is controlled by [WithSourcePath]
// and [WithSourceFunction].
type SourceStyle struct {
	Color  *Color
	Prefix AffixStyle
	Suffix AffixStyle
}

// LabelStyle decorates the text set by [WithLabel] or [CLIHandler.WithLabel].
// An empty label omits all decoration. Color applies to the label and padding.
// Width sets the minimum label width, excluding affixes, without truncation.
// Padding is centered with any extra column on the right; non-positive Width adds none.
type LabelStyle struct {
	Color  *Color
	Prefix AffixStyle
	Suffix AffixStyle
	Width  int
}

// MessageStyle decorates the log message.
// Prefix and Suffix surround the message; Color applies to the message itself.
// A nil Color adds no color.
type MessageStyle struct {
	Color  *Color
	Prefix AffixStyle
	Suffix AffixStyle
}

// AttrStyle decorates ordinary attributes without affecting built-in output.
// KeyColor also applies to the group path and separator.
// Separator is written verbatim; an empty value adds nothing.
type AttrStyle struct {
	KeyColor   *Color
	ValueColor *Color
	Separator  string
}

// AffixStyle decorates a literal prefix or suffix.
// Text is written verbatim, and Color applies only to Text.
// Empty Text produces no output; a nil Color adds no color.
type AffixStyle struct {
	Color *Color
	Text  string
}
