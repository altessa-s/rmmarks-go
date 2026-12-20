// Copyright 2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by an MIT-style license that can be
// found in the LICENSE file.

package rmmarks_test

import (
	"errors"
	"math"
	"strconv"
	"testing"

	"github.com/altessa-s/rmmarks-go"
)

// TestStatusOutsideCIntRange pins that a status too wide for a C int is named as unknown on 64-bit
// hosts.
func TestStatusOutsideCIntRange(t *testing.T) {
	if strconv.IntSize == 64 {
		for _, value := range []int64{1 << 32, 1<<32 + 3, -1 << 32} {
			if got := rmmarks.Status(value).String(); got != "unknown status" {
				t.Errorf("status %d is called %q", value, got)
			}
		}
	}
}

// TestCombinedBoxPreservesEndpoints pins that merging two boxes whose width is the largest finite
// float64 keeps the exact endpoints.
func TestCombinedBoxPreservesEndpoints(t *testing.T) {
	unit := b(0, 1, 0, 1)
	// The combined width is the largest finite float64.
	left, right := b(-math.MaxFloat64/2, .5, 0, 1), b(0, math.MaxFloat64/2, 0, 1)
	want := b(left.X0, right.X1, 0, 1)
	bands := []rmmarks.PageBox{unit}
	reading := []rmmarks.RecognizedLine{{Text: "left", Box: left}, {Text: "right", Box: right}}
	lines := []rmmarks.Line{{rmmarks.PlaceLine(reading[0]), rmmarks.PlaceLine(reading[1])}}

	got, err := rmmarks.Passages(bands, lines, nil)
	if err != nil || len(got) != 1 || got[0].Place != want {
		t.Errorf("Passages returned %v, %v", got, err)
	}

	got, err = rmmarks.PassagesFromReading(bands, reading)
	if err != nil || len(got) != 1 || got[0].Place != want {
		t.Errorf("PassagesFromReading returned %v, %v", got, err)
	}

	blocks, err := rmmarks.Blocks([]rmmarks.MarkedPassage{{Place: left}, {Place: right}})
	if err != nil || len(blocks) != 1 || blocks[0] != want {
		t.Errorf("Blocks returned %v, %v", blocks, err)
	}
}

// TestCombinedBoxWithNonFiniteExtent pins that merging boxes whose combined width overflows is
// refused with ErrInvalidArgument.
func TestCombinedBoxWithNonFiniteExtent(t *testing.T) {
	left, right := b(-math.MaxFloat64, .5, 0, 1), b(0, math.MaxFloat64, 0, 1)
	bands := []rmmarks.PageBox{b(0, 1, 0, 1)}
	reading := []rmmarks.RecognizedLine{{Text: "left", Box: left}, {Text: "right", Box: right}}
	pieces := rmmarks.Line{rmmarks.PlaceLine(reading[0]), rmmarks.PlaceLine(reading[1])}

	for _, lines := range [][]rmmarks.Line{{pieces}, each(pieces...)} {
		got, err := rmmarks.Passages(bands, lines, nil)
		if got != nil || !errors.Is(err, rmmarks.ErrInvalidArgument) {
			t.Errorf("Passages with %d lines returned %v, %v, want nil, ErrInvalidArgument", len(lines), got, err)
		}
	}

	got, err := rmmarks.PassagesFromReading(bands, reading)
	if got != nil || !errors.Is(err, rmmarks.ErrInvalidArgument) {
		t.Errorf("PassagesFromReading returned %v, %v, want nil, ErrInvalidArgument", got, err)
	}

	blocks, err := rmmarks.Blocks([]rmmarks.MarkedPassage{{Place: left}, {Place: right}})
	if blocks != nil || !errors.Is(err, rmmarks.ErrInvalidArgument) {
		t.Errorf("Blocks returned %v, %v, want nil, ErrInvalidArgument", blocks, err)
	}
}

// TestWholeLineWithNonFiniteExtent pins that a whole-line selection whose extent overflows is
// refused with ErrInvalidArgument.
func TestWholeLineWithNonFiniteExtent(t *testing.T) {
	const h = 0x1p1023

	line := rmmarks.Line{w("left", -h, 1, 0, 1), w("right", h*.875, h, 0, 1)}
	// Covering 7/8 of the line selects both words, including the one outside the band.
	got, err := rmmarks.Passages([]rmmarks.PageBox{b(-h, h*.75, 0, 1)}, []rmmarks.Line{line}, nil)
	if got != nil || !errors.Is(err, rmmarks.ErrInvalidArgument) {
		t.Errorf("Passages returned %v, %v, want nil, ErrInvalidArgument", got, err)
	}
}

// TestInvalidInputIsRefused pins that NaN and infinite boxes and other invalid arguments are
// refused by each entry point with the matching error.
func TestInvalidInputIsRefused(t *testing.T) {
	unit := b(0, 1, 0, 1)
	word := rmmarks.Line{{Text: "word", Box: unit}}
	nan := rmmarks.Line{{Text: "word", Box: rmmarks.PageBox{X0: 0, Y0: math.NaN(), X1: 1, Y1: 1}}}
	infinite := rmmarks.PageBox{X0: 0, Y0: 0, X1: math.Inf(1), Y1: 1}

	cases := []struct {
		name string
		call func() error
		want error
	}{
		{"ill-formed text", func() error {
			_, err := rmmarks.Passages([]rmmarks.PageBox{unit}, []rmmarks.Line{{{Text: "\xff", Box: unit}}}, nil)
			return err
		}, rmmarks.ErrInvalidUTF8},
		{"ill-formed separate reading", func() error {
			alone := []rmmarks.BandReading{{Band: 0, Lines: []rmmarks.Line{{{Text: "a\xc0", Box: unit}}}}}
			_, err := rmmarks.Passages([]rmmarks.PageBox{unit}, nil, alone)

			return err
		}, rmmarks.ErrInvalidUTF8},
		{"ill-formed recognized line", func() error {
			_, err := rmmarks.PassagesFromReading([]rmmarks.PageBox{unit}, []rmmarks.RecognizedLine{{Text: "\xed\xa0\x80", Box: unit}})
			return err
		}, rmmarks.ErrInvalidUTF8},
		{"ill-formed brought line", func() error {
			_, err := rmmarks.Brought([]rmmarks.Line{{{Text: "\x80", Box: unit}}}, nil, nil)
			return err
		}, rmmarks.ErrInvalidUTF8},
		{"NaN in a word", func() error {
			_, err := rmmarks.Passages([]rmmarks.PageBox{unit}, []rmmarks.Line{nan}, nil)
			return err
		}, rmmarks.ErrInvalidArgument},
		{"band extent past a double", func() error {
			_, err := rmmarks.Passages([]rmmarks.PageBox{b(-math.MaxFloat64, math.MaxFloat64, 0, 1)}, []rmmarks.Line{word}, nil)
			return err
		}, rmmarks.ErrInvalidArgument},
		{"duplicate reading keys", func() error {
			alone := []rmmarks.BandReading{{Band: 0, Lines: []rmmarks.Line{word}}, {Band: 0, Lines: []rmmarks.Line{word}}}
			_, err := rmmarks.Passages([]rmmarks.PageBox{unit}, []rmmarks.Line{word}, alone)

			return err
		}, rmmarks.ErrInvalidArgument},
		{"negative reading key", func() error {
			_, err := rmmarks.Passages([]rmmarks.PageBox{unit}, nil, []rmmarks.BandReading{{Band: -1}})
			return err
		}, rmmarks.ErrInvalidArgument},
		{"infinite recognized box", func() error {
			_, err := rmmarks.PassagesFromReading([]rmmarks.PageBox{unit}, []rmmarks.RecognizedLine{{Text: "x", Box: infinite}})
			return err
		}, rmmarks.ErrInvalidArgument},
		{"infinite passage place", func() error {
			_, err := rmmarks.Blocks([]rmmarks.MarkedPassage{{Place: infinite}})
			return err
		}, rmmarks.ErrInvalidArgument},
		{"infinite strip", func() error {
			_, err := rmmarks.Brought([]rmmarks.Line{word}, []rmmarks.MarkStrip{{OnPage: infinite, InSheet: unit}}, []int{0})
			return err
		}, rmmarks.ErrInvalidArgument},
		{"negative band number", func() error {
			_, err := rmmarks.Brought([]rmmarks.Line{word}, []rmmarks.MarkStrip{{OnPage: unit, InSheet: unit}}, []int{-2})
			return err
		}, rmmarks.ErrInvalidArgument},
		{"transform past a double", func() error {
			wide := []rmmarks.Line{{w("wide", 0, 1e300, .1, .2)}}
			_, err := rmmarks.Brought(wide, []rmmarks.MarkStrip{{OnPage: unit, InSheet: b(0, 1e-10, 0, 1)}}, []int{0})

			return err
		}, rmmarks.ErrInvalidArgument},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.call()
			if !errors.Is(err, c.want) {
				t.Fatalf("%v, want %v", err, c.want)
			}

			var rmErr *rmmarks.Error
			if !errors.As(err, &rmErr) || rmErr.Message == "" {
				t.Errorf("%#v carries no message", err)
			}
		})
	}
}

// TestAStripPastItsPairIsNotChecked pins that a strip with no band number is not validated, so it
// may hold anything.
func TestAStripPastItsPairIsNotChecked(t *testing.T) {
	// Only paired strips are read, so an unpaired one may hold anything.
	strips := []rmmarks.MarkStrip{
		{OnPage: b(0, 1, 0, 1), InSheet: b(0, 1, 0, 1)},
		{OnPage: rmmarks.PageBox{X0: math.NaN()}, InSheet: b(0, 1, 0, 1)},
	}
	if _, err := rmmarks.Brought(nil, strips, []int{0}); err != nil {
		t.Errorf("an unpaired strip is checked: %v", err)
	}
}
