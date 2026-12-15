/**
 * @author: Parth Naik
 */

package uci

import (
	"testing"

	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
)

func TestParseSquare(t *testing.T) {
	tests := []struct {
		square   string
		expected uint8
		wantErr  bool
	}{
		{"a1", 0, false},
		{"h1", 7, false},
		{"a8", 56, false},
		{"h8", 63, false},
		{"e4", 28, false},
		{"i4", 0, true},
		{"a9", 0, true},
		{"", 0, true},
	}

	for _, test := range tests {
		square, err := parseSquare(test.square)

		if (err != nil) != test.wantErr {
			t.Errorf("parseSquare(%q) error = %v", test.square, err)
			continue
		}

		if err == nil && square != test.expected {
			t.Errorf("parseSquare(%q) = %d, expected %d",
				test.square, square, test.expected)
		}
	}
}


func TestSquareToUCI(t *testing.T) {
	tests := []struct {
		square   uint8
		expected string
	}{
		{0, "a1"},
		{7, "h1"},
		{28, "e4"},
		{56, "a8"},
		{63, "h8"},
	}

	for _, test := range tests {
		result := squareToUCI(test.square)

		if result != test.expected {
			t.Errorf("squareToUCI(%d) = %s, expected %s",
				test.square, result, test.expected)
		}
	}
}


func TestMoveToUCI(t *testing.T) {
	tests := []struct {
		move     *moves.Move
		expected string
	}{
		{
			&moves.Move{From: 12, To: 28},
			"e2e4",
		},
		{
			&moves.Move{
				From:      48,
				To:        56,
				Flags:     moves.Promotion,
				Promotion: board.Queen,
			},
			"a7a8q",
		},
		{
			&moves.Move{
				From:      48,
				To:        56,
				Flags:     moves.PromotionCapture,
				Promotion: board.Knight,
			},
			"a7a8n",
		},
	}

	for _, test := range tests {
		result := moveToUCI(test.move)

		if result != test.expected {
			t.Errorf("moveToUCI() = %s, expected %s",
				result, test.expected)
		}
	}
}


func TestParseUCIMove(t *testing.T) {
	b := board.NewBoard()

	tests := []struct {
		uciMove      string
		expectedFrom uint8
		expectedTo   uint8
		wantErr      bool
	}{
		{"e2e4", 12, 28, false},
		{"g1f3", 6, 21, false},
		{"e2e5", 0, 0, true},
		{"invalid", 0, 0, true},
	}

	for _, test := range tests {
		move, err := parseUCIMove(b, test.uciMove)

		if (err != nil) != test.wantErr {
			t.Errorf("parseUCIMove(%q) error = %v", test.uciMove, err)
			continue
		}

		if err == nil {
			if move.From != test.expectedFrom || move.To != test.expectedTo {
				t.Errorf("parseUCIMove(%q) = %d to %d, expected %d to %d",
					test.uciMove, move.From, move.To,
					test.expectedFrom, test.expectedTo)
			}
		}
	}
}


func TestParseUCIPromotion(t *testing.T) {
	b, err := board.ParseFEN("7k/P7/8/8/8/8/8/7K w - - 0 1")

	if err != nil {
		t.Fatal(err)
	}

	move, err := parseUCIMove(b, "a7a8q")

	if err != nil {
		t.Fatal(err)
	}

	if move.Promotion != board.Queen {
		t.Errorf("expected queen promotion, got %d", move.Promotion)
	}

	if move.Flags != moves.Promotion {
		t.Errorf("expected promotion flag, got %d", move.Flags)
	}
}


func TestSetPositionStartpos(t *testing.T) {
	b, err := setPosition([]string{"startpos"})

	if err != nil {
		t.Fatal(err)
	}

	expected := board.NewBoard()

	if *b != *expected {
		t.Error("starting position does not match")
	}
}


func TestSetPositionFEN(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	b, err := setPosition([]string{
		"fen",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR",
		"w", "KQkq", "-", "0", "1",
	})

	if err != nil {
		t.Fatal(err)
	}

	if board.ToFEN(b) != fen {
		t.Errorf("expected FEN %q, got %q", fen, board.ToFEN(b))
	}
}


func TestSetPositionMoves(t *testing.T) {
	b, err := setPosition([]string{
		"startpos",
		"moves",
		"e2e4",
		"e7e5",
		"g1f3",
	})

	if err != nil {
		t.Fatal(err)
	}

	if b.SideToMove != board.Black {
		t.Error("expected black to move")
	}

	if !board.CheckBit(b.Pieces[board.White][board.Knight], 21) {
		t.Error("expected white knight on f3")
	}
}


func TestSetPositionInvalid(t *testing.T) {
	_, err := setPosition([]string{"invalid"})

	if err == nil {
		t.Error("expected error for invalid position")
	}
}


func TestParseUCIMoveInvalid(t *testing.T) {
	b := board.NewBoard()

	invalidMoves := []string{
		"e2e5",
		"z9z8",
		"e2",
		"e2e4q",
	}

	for _, uciMove := range invalidMoves {
		if _, err := parseUCIMove(b, uciMove); err == nil {
			t.Errorf("expected error for move %q", uciMove)
		}
	}
}
