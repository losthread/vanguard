/*
	@author: Parth Naik
*/

package moves

import (
	"testing"
	"github.com/losthread/vanguard/src/board"
)

func TestPawnAttacks(t *testing.T) {
	tests := []struct {
		name string
		square uint8
		color board.Color
		want board.Bitboard
	} {
    {"white center", 28, board.White, (1 << 35) | (1 << 37)},
    {"black center", 28, board.Black, (1 << 19) | (1 << 21)},
    {"white A-file", 8, board.White, 1 << 17},
    {"white H-file", 15, board.White, 1 << 22},
    {"black A-file", 48, board.Black, 1 << 41},
    {"black H-file", 55, board.Black, 1 << 46},
    {"white last rank", 60, board.White, 0},
    {"black first rank", 3, board.Black, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PawnAttacks(tt.square, tt.color)

			if got != tt.want {
        t.Errorf("PawnAttacks(%d, %d) = %064b, want %064b", tt.square, tt.color, got, tt.want)
			}
		})
	}
}


func TestKnightAttacks(t *testing.T) {
  tests := []struct {
    name string
    square uint8
    want board.Bitboard
  }{
    {"center", 28, (1 << 11) | (1 << 13) | (1 << 18) | (1 << 22) | (1 << 34) | (1 << 38) | (1 << 43) | (1 << 45)},
    {"corner A1", 0, (1 << 10) | (1 << 17)},
    {"corner H8", 63, (1 << 46) | (1 << 53)},
    {"edge A4", 24, (1 << 9) | (1 << 18) | (1 << 34) | (1 << 41)},
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got := KnightAttacks(tt.square)

      if got != tt.want {
        t.Errorf("KnightAttacks(%d) = %064b, want %064b", tt.square, got, tt.want)
      }
    })
  }
}


func TestBishopAttacks(t *testing.T) {
  tests := []struct {
    name string
    square uint8
    occupancy board.Bitboard
    want board.Bitboard
  } {
    {
      name: "center empty",
      square: 27,
      want: (1 << 0) | (1 << 6) | (1 << 9) | (1 << 13) | (1 << 18) | (1 << 20) | (1 << 34) | (1 << 36) | (1 << 41) | (1 << 45) | (1 << 48) | (1 << 54) | (1 << 63),
    },
    {
      name: "blocked diagonal",
      square: 27,
      occupancy: 1 << 45,
      want: (1 << 0) | (1 << 6) | (1 << 9) | (1 << 13) | (1 << 18) | (1 << 20) | (1 << 34) | (1 << 36) | (1 << 41) | (1 << 45) | (1 << 48),
    },
    {
      name: "corner A1",
      square: 0,
      want: (1 << 9) | (1 << 18) | (1 << 27) | (1 << 36) | (1 << 45) | (1 << 54) | (1 << 63),
    },
  }

	for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got := BishopAttacks(tt.square, tt.occupancy)

      if got != tt.want {
        t.Errorf("BishopAttacks(%d) = %064b, want %064b", tt.square, got, tt.want)
      }
    })
  }
}


func TestRookAttacks(t *testing.T) {
  tests := []struct {
    name string
    square uint8
    occupancy board.Bitboard
    want board.Bitboard
  }{
    {
      name: "center empty",
      square: 27,
      want: (1 << 3) | (1 << 11) | (1 << 19) | (1 << 24) | (1 << 25) | (1 << 26) | (1 << 28) | (1 << 29) | (1 << 30) | (1 << 31) | (1 << 35) | (1 << 43) | (1 << 51) | (1 << 59),
    },
    {
      name:  "blocked directions",
      square: 27,
      occupancy: (1 << 11) | (1 << 29),
      want: (1 << 11) | (1 << 19) | (1 << 24) | (1 << 25) | (1 << 26) | (1 << 28) | (1 << 29) | (1 << 35) | (1 << 43) | (1 << 51) | (1 << 59),
    },
    {
      name: "corner A1",
      square: 0,
      want: (1 << 1) | (1 << 2) | (1 << 3) | (1 << 4) | (1 << 5) | (1 << 6) | (1 << 7) | (1 << 8) | (1 << 16) | (1 << 24) | (1 << 32) | (1 << 40) | (1 << 48) | (1 << 56),
    },
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got := RookAttacks(tt.square, tt.occupancy)

      if got != tt.want {
        t.Errorf("RookAttacks(%d) = %064b, want %064b", tt.square, got, tt.want)
      }
    })
  }
}


func TestQueenAttacks(t *testing.T) {
  square := uint8(27)
  occupancy := board.Bitboard(1<<11 | 1<<45)

  got := QueenAttacks(square, occupancy)
  want := BishopAttacks(square, occupancy) | RookAttacks(square, occupancy)

  if got != want {
    t.Errorf("QueenAttacks(%d) = %064b, want %064b", square, got, want)
  }
}


func TestKingAttacks(t *testing.T) {
  tests := []struct {
    name string
    square uint8
    want board.Bitboard
  }{
    {
      name: "center",
      square: 27,
      want: (1 << 18) | (1 << 19) | (1 << 20) | (1 << 26) | (1 << 28) | (1 << 34) | (1 << 35) | (1 << 36),
    },
    {
      name: "corner A1",
      square: 0,
      want: (1 << 1) | (1 << 8) | (1 << 9),
    },
    {
      name: "corner H8",
      square: 63,
      want: (1 << 54) | (1 << 55) | (1 << 62),
    },
  }

  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      got := KingAttacks(tt.square)

      if got != tt.want {
        t.Errorf("KingAttacks(%d) = %064b, want %064b", tt.square, got, tt.want)
      }
    })
  }
}