package astisub

import (
	"errors"
	"io"
	"time"

	"github.com/asticode/go-astits"
)

// Errors
var (
	ErrNoValidTeletextPID = errors.New("astisub: no valid teletext PID")
)

type teletextCharset [96][]byte

type teletextNationalSubset [13][]byte

// Teletext PES data types
const (
	teletextPESDataTypeEBU     = "EBU"
	teletextPESDataTypeUnknown = "unknown"
)

func teletextPESDataType(dataIdentifier uint8) string { _ = "STUB: not implemented"; return "" }

// Teletext PES data unit ids
const (
	teletextPESDataUnitIDEBUNonSubtitleData = 0x2
	teletextPESDataUnitIDEBUSubtitleData    = 0x3
	teletextPESDataUnitIDStuffing           = 0xff
)

// TeletextOptions represents teletext options
type TeletextOptions struct {
	Page int
	PID  int
}

// ReadFromTeletext parses a teletext content
// http://www.etsi.org/deliver/etsi_en/300400_300499/300472/01.03.01_60/en_300472v010301p.pdf
// http://www.etsi.org/deliver/etsi_i_ets/300700_300799/300706/01_60/ets_300706e01p.pdf
// TODO Update README
// TODO Add tests
func ReadFromTeletext(r io.Reader, o TeletextOptions) (s *Subtitles, err error) {
	_ = "STUB: not implemented"
	// Init
	return nil, nil
}

// Get the teletext PID

// Create character decoder

// Create page buffer

// Loop in data

// Fetch next data

// We only parse PES data

// This data is not of interest to us

// Get time

// First and last time

// Append pages

// Dump buffer

// Parse pages

// TODO Add tests
func teletextDataTime(d *astits.DemuxerData) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// If the PID teletext option is not indicated, it will walk through the ts data until it reaches a PMT packet to
// detect the first valid teletext PID
// TODO Add tests
func teletextPID(dmx *astits.Demuxer, o TeletextOptions) (pid uint16, err error) {
	_ = "STUB: not implemented"
	// PID is in the options
	return 0, nil
}

// Loop in data

// Fetch next data

// PMT data

// Retrieve valid teletext PIDs

// No valid teletext PIDs

// Set pid

// Rewind

type teletextPageBuffer struct {
	cd             *teletextCharacterDecoder
	currentPage    *teletextPage
	donePages      []*teletextPage
	magazineNumber uint8
	pageNumber     int
	receiving      bool
}

func newTeletextPageBuffer(page int, cd *teletextCharacterDecoder) *teletextPageBuffer {
	_ = "STUB: not implemented"
	return nil
}

// TODO Add tests
func (b *teletextPageBuffer) dump(lastTime time.Time) (ps []*teletextPage) {
	_ = "STUB: not implemented"
	return nil
}

// TODO Add tests
func (b *teletextPageBuffer) process(d *astits.PESData, t time.Time) (ps []*teletextPage) {
	_ = "STUB: not implemented"
	// Data identifier
	return nil
}

// Check data type

// Loop through data units

// ID

// Length

// Offset end

// Parse data unit

// Seek to end of data unit

// Dump buffer

// TODO Add tests
func (b *teletextPageBuffer) parseDataUnit(i []byte, id uint8, t time.Time) {
	_ = "STUB: not implemented"
	// Check id
	return
}

// Field parity: i[0]&0x20 > 0
// Line offset: uint8(i[0] & 0x1f)
// Framing code

// Check framing code

// Magazine number and packet number

// Parse packet

// TODO Add tests
func (b *teletextPageBuffer) parsePacket(i []byte, magazineNumber, packetNumber uint8, t time.Time) {
	_ = "STUB: not implemented"
	return
}

// Designation code

// Parse packet

// TODO Implement

// TODO Add tests
func (b *teletextPageBuffer) parsePacketHeader(i []byte, magazineNumber uint8, t time.Time) (transmissionDone bool) {
	_ = "STUB: not implemented"
	// Page number units
	return false
}

// Page number tens

// 0xff is a reserved page number value

// Update magazine and page number

// C6

// This is a subtitle page

// C11 --> C14

// Page transmission is done

// Invalid magazine or page number

// Now that we know when the previous page ends we can add it to the done slice

// Reset

// TODO Add tests
func (b *teletextPageBuffer) parsePacketData(i []byte, packetNumber uint8) {
	_ = "STUB: not implemented"
	// Make sure the map is initialized
	return
}

// Loop through input

// TODO Add tests
func (b *teletextPageBuffer) parsePacket28And29(i []byte, packetNumber, designationCode uint8) {
	_ = "STUB: not implemented"
	// Invalid designation code
	return
}

// Triplet 1
// TODO triplet1 should be the results of hamming 24/18 decoding

// We only process x/28 format 1

// Update character decoder

// TODO Add tests
func (b *teletextPageBuffer) parsePacket30(i []byte, designationCode uint8) {
	_ = "STUB: not implemented"
	// Switch on designation code to determine format
	return
}

func (b *teletextPageBuffer) parsePacket30Format1(i []byte) {
	_ = "STUB: not implemented"
	// TODO Implement
	return
}

func (b *teletextPageBuffer) parsePacket30Format2(i []byte) {
	_ = "STUB: not implemented"
	// TODO Implement
	return
}

type teletextCharacterDecoder struct {
	c                   teletextCharset
	lastPageCharsetCode *uint8
	tripletM29          *uint32
	tripletX28          *uint32
}

func newTeletextCharacterDecoder() *teletextCharacterDecoder { _ = "STUB: not implemented"; return nil }

// TODO Add tests
func (d *teletextCharacterDecoder) setTripletM29(i uint32) { _ = "STUB: not implemented"; return }

// TODO Add tests
func (d *teletextCharacterDecoder) setTripletX28(i uint32) { _ = "STUB: not implemented"; return }

// TODO Add tests
func (d *teletextCharacterDecoder) decode(i byte) []byte { _ = "STUB: not implemented"; return nil }

// TODO Add tests
func (d *teletextCharacterDecoder) updateCharset(pageCharsetCode *uint8, force bool) {
	_ = "STUB: not implemented"
	// Charset is up to date
	return
}

// Get triplet

// Get charsets

// Update g0 with national option subset

type teletextPage struct {
	charsetCode uint8
	data        map[uint8][]byte
	end         time.Time
	rows        []int
	start       time.Time
}

func newTeletextPage(charsetCode uint8, start time.Time) *teletextPage {
	_ = "STUB: not implemented"
	return nil
}

func (p *teletextPage) parse(s *Subtitles, d *teletextCharacterDecoder, firstTime time.Time) {
	_ = "STUB: not implemented"
	// Update charset
	return
}

// No data

// Order rows

// Create item

// Loop through rows

// Append item

type decoder interface {
	decode(i byte) []byte
}

type styler interface {
	hasBeenSet() bool
	hasChanged(s *StyleAttributes) bool
	parseSpacingAttribute(i byte)
	propagateStyleAttributes(s *StyleAttributes)
	update(sa *StyleAttributes)
}

func parseTeletextRow(i *Item, d decoder, fs func() styler, row []byte) {
	_ = "STUB: not implemented"
	// Loop through columns
	return
}

// Create specific styler

// Get spacing attributes

// Style has been set

// Style has changed

// Line has started

// Append line item

// Create new line item

// Update style attributes

// Append text

// Append line item

// Append line

func appendTeletextLineItem(l *Line, li LineItem, s styler) {
	_ = "STUB: not implemented"
	// There's some text
	return
}

// Make sure inline style exists

// Get number of spaces before

// Get number of spaces after

// Propagate style attributes

// Append line item
