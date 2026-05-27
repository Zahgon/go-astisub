package astisub

import (
	"io"
	"regexp"
	"time"
)

// https://www.w3.org/TR/webvtt1/

// Constants
const (
	webvttBlockNameComment        = "comment"
	webvttBlockNameRegion         = "region"
	webvttBlockNameStyle          = "style"
	webvttBlockNameText           = "text"
	webvttDefaultStyleID          = "astisub-webvtt-default-style-id"
	webvttTimeBoundariesSeparator = "-->"
	webvttTimestampMapHeader      = "X-TIMESTAMP-MAP"
)

// Vars
var (
	bytesWebVTTItalicEndTag            = []byte("</i>")
	bytesWebVTTItalicStartTag          = []byte("<i>")
	bytesWebVTTTimeBoundariesSeparator = []byte(" " + webvttTimeBoundariesSeparator + " ")
	webVTTRegexpInlineTimestamp        = regexp.MustCompile(`<((?:\d{2,}:)?\d{2}:\d{2}\.\d{3})>`)
	webVTTRegexpTag                    = regexp.MustCompile(`(</*\s*([^\.\s]+)(\.[^\s/]*)*\s*([^/]*)\s*/*>)`)
)

type WebVTTPosition struct {
	XPosition string
	Alignment string
}

// newWebVTTPosition creates a new WebVTTPosition from a string.
// The string can be in the format "XPosition,Alignment" or just "XPosition".
func newWebVTTPosition(s string) *WebVTTPosition { _ = "STUB: not implemented"; return nil }

func (p *WebVTTPosition) String() string { _ = "STUB: not implemented"; return "" }

// parseDurationWebVTT parses a .vtt duration
func parseDurationWebVTT(i string) (time.Duration, error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}

// WebVTTTimestampMap is a structure for storing timestamps for WEBVTT's
// X-TIMESTAMP-MAP feature commonly used for syncing cue times with
// MPEG-TS streams.
type WebVTTTimestampMap struct {
	Local  time.Duration
	MpegTS int64
}

// Offset calculates and returns the time offset described by the
// timestamp map.
func (t *WebVTTTimestampMap) Offset() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// String implements Stringer interface for TimestampMap, returning
// the fully formatted header string for the instance.
func (t *WebVTTTimestampMap) String() string { _ = "STUB: not implemented"; return "" }

// https://tools.ietf.org/html/rfc8216#section-3.5
// Eg., `X-TIMESTAMP-MAP=LOCAL:00:00:00.000,MPEGTS:900000` => 10s
//
//	`X-TIMESTAMP-MAP=LOCAL:00:00:00.000,MPEGTS:180000` => 2s
func parseWebVTTTimestampMap(line string) (timestampMap *WebVTTTimestampMap, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ReadFromWebVTT parses a .vtt content
// TODO Tags (u, i, b)
// TODO Class
func ReadFromWebVTT(i io.Reader) (o *Subtitles, err error) {
	_ = "STUB: not implemented"
	// Init
	return nil, nil
}

// Skip the header

// Scan

// Fetch line

// Comment

// Empty line

// Reset block name, if we are not in the middle of CSS.
// If we are in STYLE block and the CSS is empty or we meet the right brace at the end of last line,
// then we are not in CSS and can switch to parse next WebVTT block.

// Reset WebVTTTags

// Region

// Add region styles

// Split on "="

// Switch on key

// Add region

// Style

// Time boundaries

// Set block name

// Init new item

// Reset index

// Split line on time boundaries

// Split line on space to get remaining of time data

// Parse time boundaries

// Parse style

// Add styles

// Empty

// Split line on ":"

// Switch on key

// Reset comments

// Append item

// Text

// Switch on block name

// Parse line

// This is the ID

// parseTextWebVTT parses the input line to fill the Line
func parseTextWebVTT(i string, sa *StyleAttributes) (o Line) {
	_ = "STUB: not implemented"
	// Create tokenizer
	return *new(Line)
}

// Loop

// Get next tag

// Process error

// Pop the top of stack if we meet end tag

// Only get voicename of the first <v> appears in the line

// TODO: do something with other <v> instead of ignoring

// Push the tag to stack

// Get style attribute

// Append items

func parseTextWebVTTTextToken(sa *StyleAttributes, line string) (ret []LineItem) {
	_ = "STUB: not implemented"
	// split the line by inline timestamps
	return nil
}

// get the text before the first timestamp

// get the text between the timestamps

// Parse timestamp

// formatDurationWebVTT formats a .vtt duration
func formatDurationWebVTT(i time.Duration) string { _ = "STUB: not implemented"; return "" }

// WriteToWebVTT writes subtitles in .vtt format
func (s Subtitles) WriteToWebVTT(o io.Writer) (err error) {
	_ = "STUB: not implemented"
	// Do not write anything if no subtitles
	return nil
}

// Add header

// Write X-TIMESTAMP-MAP if set

// Add regions

// Loop through subtitles

// Add comments

// Add time boundaries

// Add styles

// Add new line

// Loop through lines

// Add new line

// Remove last new line

// Write

func (l Line) webVTTBytes() (c []byte) { _ = "STUB: not implemented"; return nil }

func (li LineItem) webVTTBytes(previous, next *LineItem) (c []byte) {
	_ = "STUB: not implemented"
	// Add timestamp
	return nil
}

// Get color - only add TTMLColor-based tag if there are no WebVTT color tags

// Check if we have WebVTT color tags

// Only use TTMLColor if we don't have WebVTT color tags

// Append
