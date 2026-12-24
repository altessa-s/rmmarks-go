// Copyright 2026 ALTESSA SOLUTIONS INC.
// Use of this source code is governed by an MIT-style license that can be
// found in the LICENSE file.

package rmmarks

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// TestLargeStringsPreserveTextBuffer pins that strings larger than the text buffer chunk are
// stored without disturbing the earlier ones.
func TestLargeStringsPreserveTextBuffer(t *testing.T) {
	var m cMemory
	defer m.free()

	m.str("first")
	m.str(strings.Repeat("a", 4096))
	m.str("middle")
	m.str(strings.Repeat("b", 6144))
	m.str("last")

	if m.err != nil {
		t.Fatal(m.err)
	}

	// The three short words fit in one buffer alongside two dedicated allocations.
	if got := len(m.blocks); got != 3 {
		t.Errorf("allocated %d C buffers, want 3", got)
	}
}

// TestConverterKeepsOversizedCountError pins that after one count too large the converter keeps
// its error and returns 0 for later counts.
func TestConverterKeepsOversizedCountError(t *testing.T) {
	var c converter
	if n := c.length(math.MaxInt+1, "block count"); n != 0 || !errors.Is(c.err, ErrOutOfMemory) {
		t.Fatalf("oversized block count returned %d, %v", n, c.err)
	}

	if n := c.length(1, "band index"); n != 0 || !errors.Is(c.err, ErrOutOfMemory) {
		t.Errorf("conversion after oversized count returned %d, %v", n, c.err)
	}
}
