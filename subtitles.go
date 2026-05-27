package astisub

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// Bytes
var (
	BytesBOM           = []byte{239, 187, 191}
	bytesLineSeparator = []byte("\n")
	bytesSpace         = []byte(" ")
)

// Colors
var (
	ColorBlack   = &Color{}
	ColorBlue    = &Color{Blue: 255}
	ColorCyan    = &Color{Blue: 255, Green: 255}
	ColorGray    = &Color{Blue: 128, Green: 128, Red: 128}
	ColorGreen   = &Color{Green: 128}
	ColorLime    = &Color{Green: 255}
	ColorMagenta = &Color{Blue: 255, Red: 255}
	ColorMaroon  = &Color{Red: 128}
	ColorNavy    = &Color{Blue: 128}
	ColorOlive   = &Color{Green: 128, Red: 128}
	ColorPurple  = &Color{Blue: 128, Red: 128}
	ColorRed     = &Color{Red: 255}
	ColorSilver  = &Color{Blue: 192, Green: 192, Red: 192}
	ColorTeal    = &Color{Blue: 128, Green: 128}
	ColorYellow  = &Color{Green: 255, Red: 255}
	ColorWhite   = &Color{Blue: 255, Green: 255, Red: 255}
)

// Errors
var (
	ErrInvalidExtension   = errors.New("astisub: invalid extension")
	ErrNoSubtitlesToWrite = errors.New("astisub: no subtitles to write")
)

// HTML Escape
var (
	htmlEscaper   = strings.NewReplacer("&", "&amp;", "<", "&lt;", "\u00A0", "&nbsp;")
	htmlUnescaper = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&nbsp;", "\u00A0")
)

// Now allows testing functions using it
var Now = func() time.Time {
	return time.Now()
}

// Options represents open or write options
type Options struct {
	Filename string
	Teletext TeletextOptions
	STL      STLOptions
}

// Open opens a subtitle reader based on options
func Open(o Options) (s *Subtitles, err error) {
	_ = "STUB: not implemented"
	// Open the file
	return nil, nil
}

// Parse the content

// OpenFile opens a file regardless of other options
func OpenFile(filename string) (*Subtitles, error) { _ = "STUB: not implemented"; return nil, nil }

// Subtitles represents an ordered list of items with formatting
type Subtitles struct {
	Items    []*Item
	Metadata *Metadata
	Regions  map[string]*Region
	Styles   map[string]*Style
}

// NewSubtitles creates new subtitles
func NewSubtitles() *Subtitles { _ = "STUB: not implemented"; return nil }

// Item represents a text to show between 2 time boundaries with formatting
type Item struct {
	Comments    []string
	Index       int
	EndAt       time.Duration
	InlineStyle *StyleAttributes
	Lines       []Line
	Region      *Region
	StartAt     time.Duration
	Style       *Style
}

// String implements the Stringer interface
func (i Item) String() string { _ = "STUB: not implemented"; return "" }

// Color represents a color
type Color struct {
	Alpha, Blue, Green, Red uint8
}

// newColorFromSSAString builds a new color based on an SSA string
func newColorFromSSAString(s string, base int) (c *Color, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// newColorFromHTMLString builds a new color based on a TTML hex string (e.g., "#ffffff" or "white")
func newColorFromHTMLString(s string) (*Color, error) {
	_ = "STUB: not implemented"
	// Remove leading # if present
	return nil, nil
}

// Check for named colors

// Parse hex color (RRGGBB format)

func newColorFromWebVTTString(color string) (*Color, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SSAString expresses the color as an SSA string
func (c *Color) SSAString() string { _ = "STUB: not implemented"; return "" }

// HTMLString expresses the color as a hex string (e.g., "#ffffff")
func (c *Color) HTMLString() string { _ = "STUB: not implemented"; return "" }

// TODO Check named colors first

// WebVTTString expresses the color as a CSS color class name (e.g., "red" or "cyan")
func (c *Color) WebVTTString() string { _ = "STUB: not implemented"; return "" }

// narrator, thought
// out of vision
// noises
// song
// foreign speak

type Justification int

var (
	JustificationUnchanged = Justification(1)
	JustificationLeft      = Justification(2)
	JustificationCentered  = Justification(3)
	JustificationRight     = Justification(4)
)

// StyleAttributes represents style attributes
type StyleAttributes struct {
	SRTBold              bool
	SRTColor             *Color
	SRTItalics           bool
	SRTPosition          byte // 1-9 numpad layout
	SRTUnderline         bool
	SSAAlignment         *int
	SSAAlphaLevel        *float64
	SSAAngle             *float64 // degrees
	SSABackColour        *Color
	SSABold              *bool
	SSABorderStyle       *int
	SSAEffect            string
	SSAEncoding          *int
	SSAFontName          string
	SSAFontSize          *float64
	SSAItalic            *bool
	SSALayer             *int
	SSAMarginLeft        *int // pixels
	SSAMarginRight       *int // pixels
	SSAMarginVertical    *int // pixels
	SSAMarked            *bool
	SSAOutline           *float64 // pixels
	SSAOutlineColour     *Color
	SSAPrimaryColour     *Color
	SSAScaleX            *float64 // %
	SSAScaleY            *float64 // %
	SSASecondaryColour   *Color
	SSAShadow            *float64 // pixels
	SSASpacing           *float64 // pixels
	SSAStrikeout         *bool
	SSAUnderline         *bool
	STLBoxing            *bool
	STLColor             *Color
	STLItalics           *bool
	STLJustification     *Justification
	STLPosition          *STLPosition
	STLUnderline         *bool
	TeletextColor        *Color
	TeletextDoubleHeight *bool
	TeletextDoubleSize   *bool
	TeletextDoubleWidth  *bool
	TeletextSpacesAfter  *int
	TeletextSpacesBefore *int
	// TODO Use pointers with real types below
	TTMLBackgroundColor  *Color
	TTMLColor            *Color
	TTMLDirection        *string
	TTMLDisplay          *string
	TTMLDisplayAlign     *string
	TTMLExtent           *string
	TTMLFontFamily       *string
	TTMLFontSize         *string
	TTMLFontStyle        *string
	TTMLFontWeight       *string
	TTMLLineHeight       *string
	TTMLOpacity          *string
	TTMLOrigin           *string
	TTMLOverflow         *string
	TTMLPadding          *string
	TTMLShowBackground   *string
	TTMLTextAlign        *string
	TTMLTextDecoration   *string
	TTMLTextOutline      *string
	TTMLUnicodeBidi      *string
	TTMLVisibility       *string
	TTMLWrapOption       *string
	TTMLWritingMode      *string
	TTMLZIndex           *int
	WebVTTAlign          string
	WebVTTBold           bool
	WebVTTItalics        bool
	WebVTTLine           string
	WebVTTLines          int
	WebVTTPosition       *WebVTTPosition
	WebVTTRegionAnchor   string
	WebVTTScroll         string
	WebVTTSize           string
	WebVTTStyles         []string
	WebVTTTags           []WebVTTTag
	WebVTTUnderline      bool
	WebVTTVertical       string
	WebVTTViewportAnchor string
	WebVTTWidth          string
}

type WebVTTTag struct {
	Name       string
	Annotation string
	Classes    []string
}

func (t WebVTTTag) startTag() string { _ = "STUB: not implemented"; return "" }

func (t WebVTTTag) endTag() string { _ = "STUB: not implemented"; return "" }

func (sa *StyleAttributes) propagateSRTAttributes() {
	_ = "STUB: not implemented"
	// copy relevant attrs to WebVTT ones
	return
}

// TODO: handle non-default colors that need custom styles

// top-left

// top-center

// top-right

// middle-left

// middle-center

// middle-right

// bottom-left

// bottom-center

// bottom-right

func (sa *StyleAttributes) propagateSSAAttributes() { _ = "STUB: not implemented"; return }

func (sa *StyleAttributes) propagateSTLAttributes() { _ = "STUB: not implemented"; return }

// default to middle anyway?

// converts STL vertical position (row number) to WebVTT line percentage

// in-vision vertical position ranges from 0 to maxrows (maxrows <= 99)

// teletext vertical position ranges from 1 to 23; as webvtt line percentage starts
// from the top at 0%, substract 1 to the stl position to get a better conversion.
// Especially apparent on Shaka player, where a single line at vp 22 would be half
// out of bounds at 95% (22*100/23), and fine at 91% (21*100/23)

// Propagate STL color to TeletextColor

func (sa *StyleAttributes) propagateTeletextAttributes() { _ = "STUB: not implemented"; return }

// reference for migration: https://w3c.github.io/ttml-webvtt-mapping/
func (sa *StyleAttributes) propagateTTMLAttributes() { _ = "STUB: not implemented"; return }

//region settings
//assuming height of line as 5.33vh

//cue settings
//default TTML WritingMode is lrtb i.e. left to right, top to bottom

//region settings

//cue settings

// Propagate TTML color to STLColor for STL export

func (sa *StyleAttributes) propagateWebVTTAttributes() {
	_ = "STUB: not implemented"
	// copy relevant attrs to SRT ones
	return
}

// may be overridden by position parsing later

// Handle WebVTT position and alignment conversion

// Parse position if available

// Handle position alignment (takes precedence over WebVTTAlign)

// Handle line if available

// Set TTMLOrigin based on available position and line data

// Both position and line are available

// Only position is available, use default Y position (80% for bottom)

// Only line is available, use default X position (10% for left)

// merge - base on parent, override style attributes if defined in child
// TODO: handle more formats than just TTML
func (sa *StyleAttributes) merge(parent *StyleAttributes) { _ = "STUB: not implemented"; return }

// Metadata represents metadata
// TODO Merge attributes
type Metadata struct {
	Comments                                            []string
	Framerate                                           int
	Language                                            string
	SSACollisions                                       string
	SSAOriginalEditing                                  string
	SSAOriginalScript                                   string
	SSAOriginalTiming                                   string
	SSAOriginalTranslation                              string
	SSAPlayDepth                                        *int
	SSAPlayResX, SSAPlayResY                            *int
	SSAScriptType                                       string
	SSAScriptUpdatedBy                                  string
	SSASynchPoint                                       string
	SSATimer                                            *float64
	SSAUpdateDetails                                    string
	SSAWrapStyle                                        string
	STLCountryOfOrigin                                  string
	STLCreationDate                                     *time.Time
	STLDisplayStandardCode                              string
	STLEditorContactDetails                             string
	STLEditorName                                       string
	STLMaximumNumberOfDisplayableCharactersInAnyTextRow *int
	STLMaximumNumberOfDisplayableRows                   *int
	STLOriginalEpisodeTitle                             string
	STLPublisher                                        string
	STLRevisionDate                                     *time.Time
	STLRevisionNumber                                   int
	STLSubtitleListReferenceCode                        string
	STLTimecodeStartOfProgramme                         time.Duration
	STLTranslatedEpisodeTitle                           string
	STLTranslatedProgramTitle                           string
	STLTranslatorContactDetails                         string
	STLTranslatorName                                   string
	Title                                               string
	TTMLCopyright                                       string
	WebVTTTimestampMap                                  *WebVTTTimestampMap
}

// Region represents a subtitle's region
type Region struct {
	ID          string
	InlineStyle *StyleAttributes
	Style       *Style
}

// Style represents a subtitle's style
type Style struct {
	ID          string
	InlineStyle *StyleAttributes
	Style       *Style
}

// Line represents a set of formatted line items
type Line struct {
	Items     []LineItem
	VoiceName string
}

// String implement the Stringer interface
func (l Line) String() string { _ = "STUB: not implemented"; return "" }

// Don't add spaces here since items must contain their own space

// LineItem represents a formatted line item
type LineItem struct {
	InlineStyle *StyleAttributes
	StartAt     time.Duration
	Style       *Style
	Text        string
}

// Add adds a duration to each time boundaries. As in the time package, duration can be negative.
func (s *Subtitles) Add(d time.Duration) { _ = "STUB: not implemented"; return }

// Duration returns the subtitles duration
func (s Subtitles) Duration() time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// ForceDuration updates the subtitles duration.
// If requested duration is bigger, then we create a dummy item.
// If requested duration is smaller, then we remove useless items and we cut the last item or add a dummy item.
func (s *Subtitles) ForceDuration(d time.Duration, addDummyItem bool) {
	_ = "STUB: not implemented"
	// Requested duration is the same as the subtitles'one
	return
}

// Requested duration is bigger than subtitles'one

// Find last item before input duration and update end at

// Start at is bigger than input duration, we've found the last item

// Last index has been found

// Add dummy item with the minimum duration possible

// Fragment fragments subtitles with a specific fragment duration
func (s *Subtitles) Fragment(f time.Duration) {
	_ = "STUB: not implemented"
	// Nothing to fragment
	return
}

// Here we want to simulate fragments of duration f until there are no subtitles left in that period of time

// We loop through subtitles and process the ones that either contain the fragment start at,
// or contain the fragment end at
//
// It's useless processing subtitles contained between fragment start at and end at
//             |____________________|             <- subtitle
//           |                        |
//   fragment start at        fragment end at

// Init

// A switch is more readable here

// Subtitle contains fragment start at
// |____________________|                         <- subtitle
//           |                        |
//   fragment start at        fragment end at

// Subtitle contains fragment end at
//                         |____________________| <- subtitle
//           |                        |
//   fragment start at        fragment end at

// Insert new sub

// Update fragments boundaries

// Order

// IsEmpty returns whether the subtitles are empty
func (s Subtitles) IsEmpty() bool { _ = "STUB: not implemented"; return false }

// Merge merges subtitles i into subtitles
func (s *Subtitles) Merge(i *Subtitles) {
	_ = "STUB: not implemented"
	// Append items
	return
}

// Add regions

// Add styles

// Optimize optimizes subtitles
func (s *Subtitles) Optimize() {
	_ = "STUB: not implemented"
	// Nothing to optimize
	return
}

// Remove unused regions and style

// removeUnusedRegionsAndStyles removes unused regions and styles
func (s *Subtitles) removeUnusedRegionsAndStyles() {
	_ = "STUB: not implemented"
	// Loop through items
	return
}

// Add region

// Add style

// Loop through lines

// Loop through line items

// Add style

// Loop through regions

// Loop through style

// Order orders items
func (s *Subtitles) Order() {
	_ = "STUB: not implemented"
	// Nothing to do if less than 1 element
	return
}

// Order

// RemoveStyling removes the styling from the subtitles
func (s *Subtitles) RemoveStyling() { _ = "STUB: not implemented"; return }

// Unfragment unfragments subtitles
func (s *Subtitles) Unfragment() {
	_ = "STUB: not implemented"
	// Nothing to do if less than 1 element
	return
}

// Order

// Loop through items

// Items are the same

// Only override end time if longer

// ApplyLinearCorrection applies linear correction
func (s *Subtitles) ApplyLinearCorrection(actual1, desired1, actual2, desired2 time.Duration) {
	_ = "STUB: not implemented"
	// Get parameters
	return
}

// Loop through items

// Write writes subtitles to a file
func (s Subtitles) Write(dst string) (err error) {
	_ = "STUB: not implemented"
	// Create the file
	return nil
}

// Write the content

// parseDuration parses a duration in "00:00:00.000", "00:00:00,000" or "0:00:00:00" format
func parseDuration(i, millisecondSep string, numberOfMillisecondDigits int) (o time.Duration, err error) {
	_ = "STUB: not implemented"
	// Split milliseconds
	return *new(time.Duration), nil
}

// Invalid number of millisecond digits

// Parse milliseconds

// Split hours, minutes and seconds

// Parse seconds

// Parse minutes

// Parse hours

// Generate output

// formatDuration formats a duration
func formatDuration(i time.Duration, millisecondSep string, numberOfMillisecondDigits int) (s string) {
	_ = "STUB: not implemented"
	// Parse hours
	return ""
}

// Parse minutes

// Parse seconds

// Parse milliseconds

// appendStringToBytesWithNewLine adds a string to bytes then adds a new line
func appendStringToBytesWithNewLine(i []byte, s string) (o []byte) {
	_ = "STUB: not implemented"
	return nil
}

func htmlTokenAttribute(t *html.Token, key string) *string { _ = "STUB: not implemented"; return nil }

func escapeHTML(i string) string { _ = "STUB: not implemented"; return "" }

func unescapeHTML(i string) string { _ = "STUB: not implemented"; return "" }

func newScanner(i io.Reader) *bufio.Scanner { _ = "STUB: not implemented"; return nil }

// We have a line terminated by single newline.

// If we're at EOF, we have a final, non-terminated line. Return it.

// Request more data.
