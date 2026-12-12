/*
	@author: Parth Naik
	An internal board representation to maintain piece positions, for search, evaluation and game play
	along with some mroe info like side to move, castling rights, en passant and no of reversible moves
	for the 50 move draw rule, bitboards are very efficient at storing piece positions in 64 bit ints
	and use bitwise operations for search, eval etc.
*/

package src

import "fmt"

// white is 0 black is 1
type Color uint8
const (
	White Color = iota
	Black
)

// pawn = 0, knight = 1, bishop = 2, rook = 3, queen = 4, king = 
type Piece uint8
const (
	Pawn Piece = iota
	Knight
	Bishop
	Rook
	Queen
	King
)

type Bitboard uint64
type Board struct {
	// eg: Board b
	// board.Pieces[White][Pawn]
	Pieces [2][6]Bitboard
	SideToMove Color
	CastlingRights uint8				
	EnPassant int8 							// -1 means no en passant target square

	HalfMoveClock uint16				// clock++ if a player plays non-pawn move or non capture
	FullMoveCounter uint16			// counts total moves when both players make a move count++
}

// create and return a board in the starting position og pieces
func NewBoard() (*Board) {
	board := &Board{
		SideToMove: White,
		CastlingRights: 0b1111,
		EnPassant: -1,
		HalfMoveClock: 0,
		FullMoveCounter: 1,
	}

	// White
	board.Pieces[White][Pawn]   = 0b00000000_00000000_00000000_00000000_00000000_00000000_11111111_00000000
	board.Pieces[White][Rook]   = 0b00000000_00000000_00000000_00000000_00000000_00000000_00000000_10000001
	board.Pieces[White][Knight] = 0b00000000_00000000_00000000_00000000_00000000_00000000_00000000_01000010
	board.Pieces[White][Bishop] = 0b00000000_00000000_00000000_00000000_00000000_00000000_00000000_00100100
	board.Pieces[White][Queen]  = 0b00000000_00000000_00000000_00000000_00000000_00000000_00000000_00001000
	board.Pieces[White][King]   = 0b00000000_00000000_00000000_00000000_00000000_00000000_00000000_00010000

	// Black
	board.Pieces[Black][Pawn]   = 0b00000000_11111111_00000000_00000000_00000000_00000000_00000000_00000000
	board.Pieces[Black][Rook]   = 0b10000001_00000000_00000000_00000000_00000000_00000000_00000000_00000000
	board.Pieces[Black][Knight] = 0b01000010_00000000_00000000_00000000_00000000_00000000_00000000_00000000
	board.Pieces[Black][Bishop] = 0b00100100_00000000_00000000_00000000_00000000_00000000_00000000_00000000
	board.Pieces[Black][Queen]  = 0b00001000_00000000_00000000_00000000_00000000_00000000_00000000_00000000
	board.Pieces[Black][King]   = 0b00010000_00000000_00000000_00000000_00000000_00000000_00000000_00000000

	return board
}