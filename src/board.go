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

// Create and return a board in the starting position og pieces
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


// Marks a square as occupied
func SetBit(board Bitboard, square uint8) Bitboard {
	return board | (1 << square);	 // set 0 to 1 at position bit
}


// Sets a bit at the given position to 0
func ClearBit(board Bitboard, square uint8) Bitboard {
	return board & ^(1 << square); // complement the mask then & with board
}


// Check whether a square is occupied
func CheckBit(board Bitboard, square uint8) bool {
	/*
		board:      0 1 1 0
		mask:       0 0 1 0
		AND:        0 0 1 0   nonzero, so occupied
	*/
	return board & (1 << square) != 0
}


/** Board Struct Methods **/
// Returns all occupied squares belonging to a particular color.
func (board *Board) Occupancy(color Color) Bitboard {
  var occupancy Bitboard

  for piece := Pawn; piece <= King; piece++ {
    occupancy |= board.Pieces[color][piece]
  }

  return occupancy
}


// Returns all occupied squares on the board, regardless of color.
func (board *Board) AllOccupancy() Bitboard {
  return board.Occupancy(White) | board.Occupancy(Black)
}


// Returns the piece and color occupying a square (false if empty)
func (board *Board) PieceAt(square uint8) (Piece, Color, bool) {
	for color := White; color <= Black; color++ {
		for piece := Pawn; piece <= King; piece++ {
			if CheckBit(board.Pieces[color][piece], square) {
				return piece, color, true
			}
		}
	}

	return 0, 0, false
}