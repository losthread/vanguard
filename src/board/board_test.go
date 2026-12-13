
/*
  @author: Parth Naik
  has tests for board.go
*/

package board

import "testing"

func TestNewBoard(test *testing.T) {
  board := NewBoard()

  if board.SideToMove != White {
    test.Error("Expected White to move")
  }

  if board.CastlingRights != 0b1111 {
    test.Error("Expected all castling rights")
  }

  if board.EnPassant != -1 {
    test.Error("Expected no en passant square")
  }

  if board.Pieces[White][Pawn] != 0x000000000000FF00 {
    test.Error("incorrect White pawn positions")
  }

  if board.Pieces[Black][Pawn] != 0x00FF000000000000 {
    test.Error("incorrect Black pawn positions")
  }
}

func TestSetBit(test *testing.T) {
  var board Bitboard

  board = SetBit(board, 4)

  if !CheckBit(board, 4) {
    test.Error("expected bit 4 to be set")
  }
}

func TestClearBit(test *testing.T) {
  board := SetBit(Bitboard(0), 4)
  board = ClearBit(board, 4)

  if CheckBit(board, 4) {
    test.Error("expected bit 4 to be cleared")
  }
}

func TestCheckBit(test *testing.T) {
  board := SetBit(Bitboard(0), 4)

  if !CheckBit(board, 4) {
    test.Error("expected occupied square")
  }

  if CheckBit(board, 5) {
    test.Error("expected empty square")
  }
}

func TestOccupancy(test *testing.T) {
  board := NewBoard()

  white := board.Occupancy(White)
  black := board.Occupancy(Black)

  if white != 0x000000000000FFFF {
    test.Error("incorrect White occupancy")
  }

  if black != 0xFFFF000000000000 {
    test.Error("incorrect Black occupancy")
  }
}

func TestAllOccupancy(test *testing.T) {
  board := NewBoard()

  expected := Bitboard(0xFFFF00000000FFFF)

  if board.AllOccupancy() != expected {
    test.Error("incorrect total occupancy")
  }
}

func TestPieceAt(t *testing.T) {
  board := NewBoard()

  tests := []struct {
    square uint8
    piece  Piece
    color  Color
    found  bool
  } {
    {0, Rook, White, true},
    {4, King, White, true},
    {60, King, Black, true},
    {63, Rook, Black, true},
    {20, 0, 0, false},
  }

  for _, test := range tests {
    piece, color, found := board.PieceAt(test.square)

    if piece != test.piece || color != test.color || found != test.found {
      t.Errorf("PieceAt(%d) = (%v, %v, %v), expected (%v, %v, %v)",
        test.square, piece, color, found,
        test.piece, test.color, test.found)
    }
  }
}
