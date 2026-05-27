package astisub

import (
	"io"
	"time"
)

// Constants
const (
	srtTimeBoundariesSeparator = "-->"
)

// Vars
var (
	bytesSRTTimeBoundariesSeparator = []byte(" " + srtTimeBoundariesSeparator + " ")
)

// parseDurationSRT parses an .srt duration
func parseDurationSRT(i string) (d time.Duration, err error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}

// ReadFromSRT parses an .srt content
func ReadFromSRT(i io.Reader) (o *Subtitles, err error) {
	_ = "STUB: not implemented"
	// Init
	return nil, nil
}

// Scan

// Fetch line

// Remove BOM header

// Line contains time boundaries

// Reset style attributes

// Remove last item of previous subtitle since it should be the index.
// If the last line is empty then the item is missing an index.

// Remove trailing empty lines

// Init subtitle

// Fetch Index

// Extract time boundaries

// We do this to eliminate extra stuff like positions which are not documented anywhere

// Parse time boundaries

// Append subtitle

// Add text

// parseTextSrt parses the input line to fill the Line
func parseTextSrt(i string, sa *StyleAttributes) (o Line) {
	_ = "STUB: not implemented"
	// special handling needed for empty line
	return *new(Line)
}

// Create tokenizer

// Loop

// Get next tag

// Process error

// Get unmodified text

// Get current token

// Parse italic/bold/underline

// Parse italic/bold/underline

// Parse the color string into a Color struct

// Get style attribute

// Append item

// formatDurationSRT formats an .srt duration
func formatDurationSRT(i time.Duration) string { _ = "STUB: not implemented"; return "" }

// WriteToSRT writes subtitles in .srt format
func (s Subtitles) WriteToSRT(o io.Writer) (err error) {
	_ = "STUB: not implemented"
	// Do not write anything if no subtitles
	return nil
}

// Add BOM header

// Loop through subtitles

// Add time boundaries

// Loop through lines

// Add new line

// Remove last new line

// Write

func (l Line) srtBytes() (c []byte) { _ = "STUB: not implemented"; return nil }

func (li LineItem) srtBytes() (c []byte) {
	_ = "STUB: not implemented"
	// Get color
	return nil
}

// Get bold/italics/underline

// Get position

// Append
