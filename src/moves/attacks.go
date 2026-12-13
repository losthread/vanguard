/*
	@author: Parth Naik
	Move generation module
	Mainly has 2 types pseudo-legal and legal w.r.t chess rules
	Pseudo legal is where moves follow piece ove rules but not things like if they'll leave king in check
	Legal is where strictly legal chess moves are generated

	Here we will first generate all pseudo legal moves
	Then filter to get the legal moves
*/

package moves

import "github.com/losthread/vanguard/src/board"

/* Attack genration*/
// Generate pawn attack squares
func PawnAttacks(square uint8, color board.Color) board.Bitboard {
	/*
		Rules:
		White pawns attack one diagonal forward (towars rank 8) square
		Black pawns attack one diagonal forward (towars rank 1) square
		Cant attack when on 1st or 8th rank
		Pawn on A file can't atk left, pawn on H file can't atk right
	*/
	var attacks board.Bitboard

	// eg for sq. 28 the file is 4 and rank is 3
	file := square % 8
	rank := square / 8 

	if color == board.White {
		// rank is index 0-7 for 1-8 on board
		if rank < 7 {
			// file 0 is A and 7 is H
			if file > 0 {
				attacks |= board.Bitboard(1) << (square + 7)
			}

			if file < 7 {
				attacks |= board.Bitboard(1) << (square + 9)
			}
		}
	} else { // color is black
		if rank > 0 {
			if file > 0 {
				attacks |= board.Bitboard(1) << (square - 9)
			}

			if file < 7 {
				attacks |= board.Bitboard(1) << (square - 7)
			}
		}
	}

	return attacks
}
                        
// Generate knight attack squares
func KnightAttacks() {

}   


// Generate bishop attack squares
func BishopAttacks() {

}


// Generate rook attack squares
func RookAttacks() {

}


// Generate queen attack squares
func QueenAttacks() {

}


// Generate king attack squares
func KingAttacks() {

}