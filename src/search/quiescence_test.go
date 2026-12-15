/**
  @author: Parth Naik
*/

package search

import (
	"github.com/losthread/vanguard/src/board"
	"testing"
)

// test quiescence on a quiet position
func TestQuiescenceStandPat(t *testing.T) {
	b := board.NewBoard()
	expected := EvaluatePosition(b)

	score := quiescence(b, -Infinity, Infinity)

	if score != expected {
		t.Errorf("expected score %d, got %d", expected, score)
	}
}

// test beta cutoff
func TestQuiescenceBetaCutoff(t *testing.T) {
	b := board.NewBoard()
	beta := -100

	score := quiescence(b, -Infinity, beta)

	if score != beta {
		t.Errorf("expected beta cutoff score %d, got %d", beta, score)
	}
}

// test alpha update from stand pat
func TestQuiescenceAlphaUpdate(t *testing.T) {
	b := board.NewBoard()
	expected := EvaluatePosition(b)

	score := quiescence(b, expected-10, Infinity)

	if score != expected {
		t.Errorf("expected score %d, got %d", expected, score)
	}
}

// test winning capture
func TestQuiescenceCapture(t *testing.T) {
	b, err := board.ParseFEN("q7/7k/8/8/8/8/8/R6K w - - 0 1")

	if err != nil {
		t.Fatal(err)
	}

	standPat := EvaluatePosition(b)
	score := quiescence(b, -Infinity, Infinity)

	if score <= standPat {
		t.Errorf("expected capture to improve score above %d, got %d", standPat, score)
	}
}

// test promotion
func TestQuiescencePromotion(t *testing.T) {
	b, err := board.ParseFEN("7k/P7/8/8/8/8/8/7K w - - 0 1")

	if err != nil {
		t.Fatal(err)
	}

	standPat := EvaluatePosition(b)
	score := quiescence(b, -Infinity, Infinity)

	if score <= standPat {
		t.Errorf("expected promotion to improve score above %d, got %d", standPat, score)
	}
}

// test en passant capture
func TestQuiescenceEnPassant(t *testing.T) {
	b, err := board.ParseFEN("7k/8/8/3pP3/8/8/8/7K w - d6 0 1")

	if err != nil {
		t.Fatal(err)
	}

	standPat := EvaluatePosition(b)
	score := quiescence(b, -Infinity, Infinity)

	if score <= standPat {
		t.Errorf("expected en passant to improve score above %d, got %d", standPat, score)
	}
}

// test that quiescence does not modify the original board
func TestQuiescenceBoardIntegrity(t *testing.T) {
	b, err := board.ParseFEN("q7/7k/8/8/8/8/8/R6K w - - 0 1")

	if err != nil {
		t.Fatal(err)
	}

	original := *b

	quiescence(b, -Infinity, Infinity)

	if *b != original {
		t.Error("quiescence modified the original board")
	}
}
