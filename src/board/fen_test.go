/**
 * @author: Parth Naik
 * FEN parsing and serialization tests
 */

package board

import "testing"

func TestParseFEN(t *testing.T) {
	tests := []struct {
		name            string
		fen             string
		sideToMove      Color
		castlingRights  uint8
		enPassant       int8
		halfMoveClock   uint16
		fullMoveCounter uint16
	}{
		{
			name:            "starting_position",
			fen:             "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			sideToMove:      White,
			castlingRights:  0b1111,
			enPassant:       -1,
			halfMoveClock:   0,
			fullMoveCounter: 1,
		},
		{
			name:            "black_to_move",
			fen:             "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 12 8",
			sideToMove:      Black,
			castlingRights:  0b1111,
			enPassant:       -1,
			halfMoveClock:   12,
			fullMoveCounter: 8,
		},
		{
			name:            "en_passant",
			fen:             "r3k2r/8/8/3pP3/8/8/8/R3K2R w KQkq d6 17 42",
			sideToMove:      White,
			castlingRights:  0b1111,
			enPassant:       43,
			halfMoveClock:   17,
			fullMoveCounter: 42,
		},
		{
			name:            "no_castling_rights",
			fen:             "4k3/8/8/8/8/8/8/4K3 w - - 0 1",
			sideToMove:      White,
			castlingRights:  0,
			enPassant:       -1,
			halfMoveClock:   0,
			fullMoveCounter: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b, err := ParseFEN(test.fen)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if b.SideToMove != test.sideToMove {
				t.Errorf("expected side to move %d, got %d", test.sideToMove, b.SideToMove)
			}

			if b.CastlingRights != test.castlingRights {
				t.Errorf("expected castling rights %04b, got %04b", test.castlingRights, b.CastlingRights)
			}

			if b.EnPassant != test.enPassant {
				t.Errorf("expected en passant square %d, got %d", test.enPassant, b.EnPassant)
			}

			if b.HalfMoveClock != test.halfMoveClock {
				t.Errorf("expected halfmove clock %d, got %d", test.halfMoveClock, b.HalfMoveClock)
			}

			if b.FullMoveCounter != test.fullMoveCounter {
				t.Errorf("expected fullmove counter %d, got %d", test.fullMoveCounter, b.FullMoveCounter)
			}
		})
	}
}

func TestParseFENPiecePlacement(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	b, err := ParseFEN(fen)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := NewBoard()

	for color := White; color <= Black; color++ {
		for piece := Pawn; piece <= King; piece++ {
			if b.Pieces[color][piece] != expected.Pieces[color][piece] {
				t.Errorf("piece placement mismatch for color %d, piece %d", color, piece)
			}
		}
	}
}

func TestParseFENInvalid(t *testing.T) {
	tests := []struct {
		name string
		fen  string
	}{
		{
			name: "missing_fields",
			fen:  "8/8/8/8/8/8/8/8 w - - 0",
		},
		{
			name: "too_many_fields",
			fen:  "8/8/8/8/8/8/8/8 w - - 0 1 extra",
		},
		{
			name: "too_few_ranks",
			fen:  "8/8/8/8/8/8/8 w - - 0 1",
		},
		{
			name: "too_many_files",
			fen:  "9/8/8/8/8/8/8/8 w - - 0 1",
		},
		{
			name: "too_few_files",
			fen:  "7/8/8/8/8/8/8/8 w - - 0 1",
		},
		{
			name: "invalid_piece",
			fen:  "8/8/8/8/8/8/8/7X w - - 0 1",
		},
		{
			name: "invalid_side",
			fen:  "8/8/8/8/8/8/8/8 x - - 0 1",
		},
		{
			name: "invalid_castling_right",
			fen:  "8/8/8/8/8/8/8/8 w KX - 0 1",
		},
		{
			name: "duplicate_castling_right",
			fen:  "8/8/8/8/8/8/8/8 w KK - 0 1",
		},
		{
			name: "invalid_en_passant_file",
			fen:  "8/8/8/8/8/8/8/8 w - i6 0 1",
		},
		{
			name: "invalid_en_passant_rank",
			fen:  "8/8/8/8/8/8/8/8 w - d3 0 1",
		},
		{
			name: "invalid_halfmove_clock",
			fen:  "8/8/8/8/8/8/8/8 w - - abc 1",
		},
		{
			name: "invalid_fullmove_counter",
			fen:  "8/8/8/8/8/8/8/8 w - - 0 0",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := ParseFEN(test.fen)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestToFEN(t *testing.T) {
	tests := []struct {
		name string
		fen  string
	}{
		{
			name: "starting_position",
			fen:  "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		},
		{
			name: "black_to_move",
			fen:  "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 12 8",
		},
		{
			name: "en_passant",
			fen:  "r3k2r/8/8/3pP3/8/8/8/R3K2R w KQkq d6 17 42",
		},
		{
			name: "no_castling_rights",
			fen:  "4k3/8/8/8/8/8/8/4K3 w - - 0 1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b, err := ParseFEN(test.fen)

			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}

			got := ToFEN(b)

			if got != test.fen {
				t.Errorf("expected %q, got %q", test.fen, got)
			}
		})
	}
}

func TestFENRoundTrip(t *testing.T) {
	original := NewBoard()

	fen := ToFEN(original)

	parsed, err := ParseFEN(fen)

	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if *parsed != *original {
		t.Errorf("board mismatch after FEN round trip")
	}
}
