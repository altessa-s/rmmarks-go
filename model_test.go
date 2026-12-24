// Copyright 2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by an MIT-style license that can be
// found in the LICENSE file.

package rmmarks_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/altessa-s/rmmarks-go"
)

// TestBoxesGoIntoAFrameAndBack pins that Within and Inside map a box into a frame and back to the
// same box.
func TestBoxesGoIntoAFrameAndBack(t *testing.T) {
	frame, cut, page := b(.25, .75, .25, .75), b(0, .5, 0, 1), b(.25, .5, .25, .75)
	if got := cut.Within(frame); !boxEqual(got, page) {
		t.Errorf("within: %v, want %v", got, page)
	}

	if got := page.Inside(frame); !boxEqual(got, cut) {
		t.Errorf("inside: %v, want %v", got, cut)
	}

	frame, page = b(.1, .8, .2, .6), b(.3, .5, .3, .4)
	if got := page.Inside(frame).Within(frame); !boxEqual(got, page) {
		t.Errorf("round trip: %v, want %v", got, page)
	}
}

// TestFrameWithLargeOffset pins that Inside and Within stay exact for a frame offset near the
// largest float64.
func TestFrameWithLargeOffset(t *testing.T) {
	const h = 0x1p1023

	frame, page, cut := b(-h, 0, 0, 1), b(h, h, 0, 1), b(2, 2, 0, 1)

	if got := page.Inside(frame); got != cut {
		t.Errorf("inside: %v, want %v", got, cut)
	}

	if got := cut.Within(frame); got != page {
		t.Errorf("within: %v, want %v", got, page)
	}
}

// TestAFlatFrameLeavesTheBoxAlone pins that a frame with no width or height, or an inverted one,
// leaves the box unchanged, and that a box past its frame is clamped.
func TestAFlatFrameLeavesTheBoxAlone(t *testing.T) {
	page, flat := b(.3, .5, .3, .4), b(.5, .5, .5, .5)
	if got := page.Inside(flat); !boxEqual(got, page) {
		t.Errorf("inside a flat frame: %v", got)
	}

	if got := page.Within(flat); !boxEqual(got, flat) {
		t.Errorf("within a flat frame: %v", got)
	}

	if got := page.Inside(b(.8, .2, 0, 1)); !boxEqual(got, page) {
		t.Errorf("inside an inverted frame: %v", got)
	}

	if got := b(-1, 2, -1, 2).Within(b(.1, .8, .2, .6)); got.X0 >= 0 {
		t.Errorf("a box past its frame is clamped: %v", got)
	}
}

// TestAPageWithoutMarksIsEmpty pins that IsEmpty is true for a nil page and for one with no bands.
func TestAPageWithoutMarksIsEmpty(t *testing.T) {
	var none *rmmarks.MarkedPage
	if !none.IsEmpty() {
		t.Error("a nil page is not empty")
	}

	if !(&rmmarks.MarkedPage{}).IsEmpty() {
		t.Error("a page without marks is not empty")
	}

	band := rmmarks.MarkBand{Box: b(.25, .5, .25, .75), Color: 0xFEFD60}
	if band.Item != nil {
		t.Error("an item by default")
	}

	if (&rmmarks.MarkedPage{Bands: []rmmarks.MarkBand{band}}).IsEmpty() {
		t.Error("a page with a band is empty")
	}

	highlight := rmmarks.MarkedHighlight{Text: "слово", Band: band}
	if (&rmmarks.MarkedPage{Highlights: []rmmarks.MarkedHighlight{highlight}}).IsEmpty() {
		t.Error("a page with a highlight is empty")
	}
}

// TestARecognizedLineIsPlacedAsOnePiece pins that PlaceLine gives a one-piece line with the text
// and box of the recognized line.
func TestARecognizedLineIsPlacedAsOnePiece(t *testing.T) {
	line := rmmarks.RecognizedLine{Text: "Здесь отмечено одно", Box: b(.25, .5, .25, .75)}

	placed := rmmarks.PlaceLine(line)
	if placed.Text != line.Text || !boxEqual(placed.Box, line.Box) {
		t.Errorf("placed: %+v, want %+v", placed, line)
	}
}

// TestConstantsAreTheLibrarys pins that the version and thresholds match those of the C library
// and its vendored VERSION file.
func TestConstantsAreTheLibrarys(t *testing.T) {
	version, thresholds := rmmarks.CConstants()
	if version != rmmarks.Version {
		t.Errorf("version: C %q, Go %q", version, rmmarks.Version)
	}

	want := [5]float64{rmmarks.PastTheMiddle, rmmarks.WholeLine, rmmarks.LeastWidth, rmmarks.LeastTouch, rmmarks.WithinALine}
	if thresholds != want {
		t.Errorf("thresholds: C %v, Go %v", thresholds, want)
	}

	vendored, err := os.ReadFile(filepath.Join("internal", "clib", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	// update-clib records git describe, which includes the revision for a snapshot.
	got := strings.TrimSpace(string(vendored))

	tag, _, _ := strings.Cut(got, "-")
	if tag != "v"+rmmarks.Version {
		t.Errorf("vendored tree is %q, Version %q", got, rmmarks.Version)
	}
}

// TestStatusesHaveNames pins that every defined status has a name and an undefined one is called
// unknown.
func TestStatusesHaveNames(t *testing.T) {
	for _, s := range []rmmarks.Status{rmmarks.StatusOK, rmmarks.StatusInvalidArgument, rmmarks.StatusOutOfMemory, rmmarks.StatusInvalidUTF8} {
		if name := s.String(); name == "" || name == "unknown status" {
			t.Errorf("status %d is called %q", int(s), name)
		}
	}

	if got := rmmarks.Status(999).String(); got != "unknown status" {
		t.Errorf("status 999 is called %q", got)
	}
}

// TestErrorIsMatchesByStatus pins that errors.Is matches an Error to the sentinel of its status,
// also through a wrap, and that a nil Error matches nothing.
func TestErrorIsMatchesByStatus(t *testing.T) {
	err := error(&rmmarks.Error{Status: rmmarks.StatusInvalidUTF8, Message: "anything"})
	if !errors.Is(err, rmmarks.ErrInvalidUTF8) {
		t.Error("does not match its sentinel")
	}

	if errors.Is(err, rmmarks.ErrInvalidArgument) {
		t.Error("matches another sentinel")
	}

	if !errors.Is(fmt.Errorf("wrapped: %w", err), rmmarks.ErrInvalidUTF8) {
		t.Error("does not match through a wrap")
	}

	var none *rmmarks.Error
	if none.Is(rmmarks.ErrInvalidUTF8) || rmmarks.ErrInvalidUTF8.Is(none) {
		t.Error("a nil *Error matches")
	}

	if got := none.Error(); got != "rmmarks: <nil>" {
		t.Errorf("nil spells %q", got)
	}

	if got := err.Error(); got != "rmmarks: invalid UTF-8: anything" {
		t.Errorf("spells %q", got)
	}

	if got := rmmarks.ErrOutOfMemory.Error(); got != "rmmarks: out of memory" {
		t.Errorf("sentinel spells %q", got)
	}
}
