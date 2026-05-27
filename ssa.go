package astisub

import (
	"io"
	"regexp"
	"time"
)

// https://www.matroska.org/technical/specs/subtitles/ssa.html
// http://moodub.free.fr/video/ass-specs.doc
// https://en.wikipedia.org/wiki/SubStation_Alpha

// SSA alignment
const (
	ssaAlignmentCentered              = 2
	ssaAlignmentLeft                  = 1
	ssaAlignmentLeftJustifiedTopTitle = 5
	ssaAlignmentMidTitle              = 8
	ssaAlignmentRight                 = 3
	ssaAlignmentTopTitle              = 4
)

// SSA border styles
const (
	ssaBorderStyleOpaqueBox            = 3
	ssaBorderStyleOutlineAndDropShadow = 1
)

// SSA collisions
const (
	ssaCollisionsNormal  = "Normal"
	ssaCollisionsReverse = "Reverse"
)

// SSA event categories
const (
	ssaEventCategoryCommand  = "Command"
	ssaEventCategoryComment  = "Comment"
	ssaEventCategoryDialogue = "Dialogue"
	ssaEventCategoryMovie    = "Movie"
	ssaEventCategoryPicture  = "Picture"
	ssaEventCategorySound    = "Sound"
)

// SSA event format names
const (
	ssaEventFormatNameEffect  = "Effect"
	ssaEventFormatNameEnd     = "End"
	ssaEventFormatNameLayer   = "Layer"
	ssaEventFormatNameMarginL = "MarginL"
	ssaEventFormatNameMarginR = "MarginR"
	ssaEventFormatNameMarginV = "MarginV"
	ssaEventFormatNameMarked  = "Marked"
	ssaEventFormatNameName    = "Name"
	ssaEventFormatNameStart   = "Start"
	ssaEventFormatNameStyle   = "Style"
	ssaEventFormatNameText    = "Text"
)

// SSA script info names
const (
	ssaScriptInfoNameCollisions          = "Collisions"
	ssaScriptInfoNameOriginalEditing     = "Original Editing"
	ssaScriptInfoNameOriginalScript      = "Original Script"
	ssaScriptInfoNameOriginalTiming      = "Original Timing"
	ssaScriptInfoNameOriginalTranslation = "Original Translation"
	ssaScriptInfoNamePlayDepth           = "PlayDepth"
	ssaScriptInfoNamePlayResX            = "PlayResX"
	ssaScriptInfoNamePlayResY            = "PlayResY"
	ssaScriptInfoNameScriptType          = "ScriptType"
	ssaScriptInfoNameScriptUpdatedBy     = "Script Updated By"
	ssaScriptInfoNameSynchPoint          = "Synch Point"
	ssaScriptInfoNameTimer               = "Timer"
	ssaScriptInfoNameTitle               = "Title"
	ssaScriptInfoNameUpdateDetails       = "Update Details"
	ssaScriptInfoNameWrapStyle           = "WrapStyle"
)

// SSA section names
const (
	ssaSectionNameEvents     = "events"
	ssaSectionNameScriptInfo = "script.info"
	ssaSectionNameStyles     = "styles"
	ssaSectionNameUnknown    = "unknown"
)

// SSA style format names
const (
	ssaStyleFormatNameAlignment       = "Alignment"
	ssaStyleFormatNameAlphaLevel      = "AlphaLevel"
	ssaStyleFormatNameAngle           = "Angle"
	ssaStyleFormatNameBackColour      = "BackColour"
	ssaStyleFormatNameBold            = "Bold"
	ssaStyleFormatNameBorderStyle     = "BorderStyle"
	ssaStyleFormatNameEncoding        = "Encoding"
	ssaStyleFormatNameFontName        = "Fontname"
	ssaStyleFormatNameFontSize        = "Fontsize"
	ssaStyleFormatNameItalic          = "Italic"
	ssaStyleFormatNameMarginL         = "MarginL"
	ssaStyleFormatNameMarginR         = "MarginR"
	ssaStyleFormatNameMarginV         = "MarginV"
	ssaStyleFormatNameName            = "Name"
	ssaStyleFormatNameOutline         = "Outline"
	ssaStyleFormatNameOutlineColour   = "OutlineColour"
	ssaStyleFormatNamePrimaryColour   = "PrimaryColour"
	ssaStyleFormatNameScaleX          = "ScaleX"
	ssaStyleFormatNameScaleY          = "ScaleY"
	ssaStyleFormatNameSecondaryColour = "SecondaryColour"
	ssaStyleFormatNameShadow          = "Shadow"
	ssaStyleFormatNameSpacing         = "Spacing"
	ssaStyleFormatNameStrikeout       = "Strikeout"
	ssaStyleFormatNameTertiaryColour  = "TertiaryColour"
	ssaStyleFormatNameUnderline       = "Underline"
)

// SSA regexp
var ssaRegexpEffect = regexp.MustCompile(`\{[^\{]+\}`)

// ReadFromSSA parses an .ssa content
func ReadFromSSA(i io.Reader) (o *Subtitles, err error) { _ = "STUB: not implemented"; return nil, nil }

// ReadFromSSAWithOptions parses an .ssa content
func ReadFromSSAWithOptions(i io.Reader, opts SSAOptions) (o *Subtitles, err error) {
	_ = "STUB: not implemented"
	// Init
	return nil, nil
}

// Scan

// Fetch line

// Remove BOM header

// Empty line

// Section name

// Unknown section

// Comment

// Split on ":"

// Switch on section name

// Parse format

// No format provided

// Switch on section name

// Set metadata

// Loop through styles

// Loop through events

// Only process dialogues

// Build item

// Append item

// newColorFromSSAColor builds a new color based on an SSA color
func newColorFromSSAColor(i string) (_ *Color, _ error) {
	_ = "STUB: not implemented"
	// Empty
	return nil, nil
}

// Check whether input is decimal or hexadecimal

// newSSAColorFromColor builds a new SSA color based on a color
func newSSAColorFromColor(i *Color) string { _ = "STUB: not implemented"; return "" }

// ssaScriptInfo represents an SSA script info block
type ssaScriptInfo struct {
	collisions          string
	comments            []string
	originalEditing     string
	originalScript      string
	originalTiming      string
	originalTranslation string
	playDepth           *int
	playResX, playResY  *int
	scriptType          string
	scriptUpdatedBy     string
	synchPoint          string
	timer               *float64
	title               string
	updateDetails       string
	wrapStyle           string
}

// newSSAScriptInfo builds an SSA script info block based on metadata
func newSSAScriptInfo(m *Metadata) (o *ssaScriptInfo) {
	_ = "STUB: not implemented"
	// Init
	return nil
}

// Add metadata

// parse parses a script info header/content
func (b *ssaScriptInfo) parse(header, content string) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Int

// Float

// metadata returns the block as Metadata
func (b *ssaScriptInfo) metadata() *Metadata { _ = "STUB: not implemented"; return nil }

// bytes returns the block as bytes
func (b *ssaScriptInfo) bytes() (o []byte) { _ = "STUB: not implemented"; return nil }

// ssaStyle represents an SSA style
type ssaStyle struct {
	alignment       *int
	alphaLevel      *float64
	angle           *float64 // degrees
	backColour      *Color
	bold            *bool
	borderStyle     *int
	encoding        *int
	fontName        string
	fontSize        *float64
	italic          *bool
	outline         *float64 // pixels
	outlineColour   *Color
	marginLeft      *int // pixels
	marginRight     *int // pixels
	marginVertical  *int // pixels
	name            string
	primaryColour   *Color
	scaleX          *float64 // %
	scaleY          *float64 // %
	secondaryColour *Color
	shadow          *float64 // pixels
	spacing         *float64 // pixels
	strikeout       *bool
	underline       *bool
}

// newSSAStyleFromStyle returns an SSA style based on a Style
func newSSAStyleFromStyle(i Style) *ssaStyle { _ = "STUB: not implemented"; return nil }

// newSSAStyleFromString returns an SSA style based on an input string and a format
func newSSAStyleFromString(content string, format map[int]string) (s *ssaStyle, err error) {
	_ = "STUB: not implemented"
	// Split content
	return nil, nil
}

// Not enough items

// Loop through items

// Index not found in format

// Switch on attribute name

// Bool

// Color

// Build color

// Set color

// Float

// Parse float

// Set float

// Int

// Parse int

// Set int

// String

// ssaUpdateFormat updates an SSA format
func ssaUpdateFormat(n string, formatMap map[string]bool, format []string) []string {
	_ = "STUB: not implemented"
	return nil
}

// updateFormat updates the format based on the non empty fields
func (s ssaStyle) updateFormat(formatMap map[string]bool, format []string) []string {
	_ = "STUB: not implemented"
	return nil
}

// string returns the block as a string
func (s ssaStyle) string(format []string) string { _ = "STUB: not implemented"; return "" }

// Bool

// Color

// Float

// Int

// String

// style converts ssaStyle to Style
func (s ssaStyle) style() (o *Style) { _ = "STUB: not implemented"; return nil }

// ssaEvent represents an SSA event
type ssaEvent struct {
	category       string
	effect         string
	end            time.Duration
	layer          *int
	marked         *bool
	marginLeft     *int // pixels
	marginRight    *int // pixels
	marginVertical *int // pixels
	name           string
	start          time.Duration
	style          string
	text           string
}

// newSSAEventFromItem returns an SSA Event based on an input item
func newSSAEventFromItem(i Item) (e *ssaEvent) {
	_ = "STUB: not implemented"
	// Init
	return nil
}

// Style

// Inline style

// Text

// newSSAEventFromString returns an SSA event based on an input string and a format
func newSSAEventFromString(header, content string, format map[int]string) (e *ssaEvent, err error) {
	_ = "STUB: not implemented"
	// Split content
	return nil, nil
}

// Not enough items

// Last item may contain commas, therefore we need to fix it

// Loop through items

// Index not found in format

// Switch on attribute name

// Duration

// Parse duration

// Set duration

// Int

// Parse int

// Set int

// String

// *Default is reserved
// http://www.tcax.org/docs/ass-specs.htm

// Marked

// item converts an SSA event to an Item
func (e *ssaEvent) item(styles map[string]*Style) (i *Item, err error) {
	_ = "STUB: not implemented"
	// Init item
	return nil, nil
}

// Set style

// Sometimes there's an "*" before the style name (e.g. with ffmpeg)

// \N and \n are both valid new line characters in SSA

// Loop through lines

// Init

// Extract effects

// Loop through matches

// Add line

// formatDurationSSA formats an .ssa duration
func formatDurationSSA(i time.Duration) string { _ = "STUB: not implemented"; return "" }

// string returns the block as a string
func (e *ssaEvent) string(format []string) string { _ = "STUB: not implemented"; return "" }

// Duration

// Marked

// Int

// String

// parseDurationSSA parses an .ssa duration
func parseDurationSSA(i string) (time.Duration, error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}

// WriteToSSA writes subtitles in .ssa format
func (s Subtitles) WriteToSSA(o io.Writer) (err error) {
	_ = "STUB: not implemented"
	// Do not write anything if no subtitles
	return nil
}

// Write Script Info block

// Write Styles block

// Header

// Format

// Styles

// Write

// Write Events block

// Header

// Format
// We need to declare those 9 columns here otherwise VLC doesn't display subtitles properly

// Styles

// Write

// SSAOptions
type SSAOptions struct {
	OnUnknownSectionName func(name string)
	OnInvalidLine        func(line string)
}

func defaultSSAOptions() SSAOptions { _ = "STUB: not implemented"; return *new(SSAOptions) }
