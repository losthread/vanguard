/*
	@author: Parth Naik
	Move generation module
	Mainly has 2 types pseudo-legal and legal w.r.t chess rules
	Pseudo legal is where moves follow piece move rules but not situations like: if they'll leave the king in check
	Legal is where strictly legal chess moves are generated

	Here we will generate all pseudo legal attacks
*/

package moves

import "github.com/losthread/vanguard/src/board"

/* Attack genration (note: all these are pseudo legal moves) */
// Generate pawn attack squares
func PawnAttacks(square uint8, color board.Color) board.Bitboard {
	/*
		Rules:
		White pawns attack one diagonal forward (towards rank 8) square
		Black pawns attack one diagonal forward (towards rank 1) square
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
func KnightAttacks(square uint8) board.Bitboard {
  /*
    Rules:
    Attacks should kinda form an 'L' shape like 2 steps in on direction, and one step sideways
    final position of a knight differs by {x, y} either {±2, ±1} or {±1, ±2} from original
  */
  var attacks board.Bitboard

  // eg for sq. 28 the file is 4 and rank is 3
  file := int(square % 8)
  rank := int(square / 8)

  offsets := [8][2]int{
    {1, 2},
    {-1, 2},
    {2, 1},
    {2, -1},
    {1, -2},
    {-1, -2},
    {-2, 1},
    {-2, -1},
  }

  for _, offset := range offsets {
    targetFile := file + offset[0]
    targetRank := rank + offset[1]

    if targetFile >= 0 && targetFile <= 7 && targetRank >= 0 && targetRank <= 7 {
      targetSquare := targetRank * 8 + targetFile
      attacks |= board.Bitboard(1) << targetSquare
    }
  }
  return attacks
}


// Generate bishop attack squares
func BishopAttacks(square uint8, occupancy board.Bitboard) board.Bitboard {
  /*
    Rules:
    Bishops attack diagonally in all 4 directions
    It cant go over pieces like the knight so we have to skip a diagonal's further squares
    if one is occupied
  */
  var attacks board.Bitboard

  // eg for sq. 28 the file is 4 and rank is 3
  file := int(square % 8)
  rank := int(square / 8)

  offsets := [28][2]int{
    {1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}, {7, 7},
    {-1, 1}, {-2, 2}, {-3, 3}, {-4, 4}, {-5, 5}, {-6, 6}, {-7, 7},
    {1, -1}, {2, -2}, {3, -3}, {4, -4}, {5, -5}, {6, -6}, {7, -7},
    {-1, -1}, {-2, -2}, {-3, -3}, {-4, -4}, {-5, -5}, {-6, -6}, {-7, -7},
  }

  for i := 0; i < len(offsets); i++ {
    offset := offsets[i]

    targetFile := file + offset[0]
    targetRank := rank + offset[1]

    if targetFile < 0 || targetFile > 7 || targetRank < 0 || targetRank > 7 {
      continue
    }

    targetSquare := uint8(targetRank * 8 + targetFile)
    attacks |= board.Bitboard(1) << targetSquare

    // check if any square in the diagonal is takens and skip the whole thing
    if board.CheckBit(occupancy, targetSquare) {
      i = ((i / 7) + 1) * 7 - 1
    }
  }

  return attacks
}


// Generate rook attack squares
func RookAttacks(square uint8, occupancy board.Bitboard) board.Bitboard {
	/*
		Rules:
		Can only atk in a straight line
		it can't jump over pieces so if a file/rank is blocked further then skip it
	*/

	var attacks board.Bitboard

	// eg for sq. 28 the file is 4 and rank is 3
	file := int(square % 8)
	rank := int(square / 8)

  offsets := [28][2]int{
    {0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}, {0, 6}, {0, 7},
    {0, -1}, {0, -2}, {0, -3}, {0, -4}, {0, -5}, {0, -6}, {0, -7},
    {1, 0}, {2, 0}, {3, 0}, {4, 0}, {5, 0}, {6, 0}, {7, 0},
    {-1, 0}, {-2, 0}, {-3, 0}, {-4, 0}, {-5, 0}, {-6, 0}, {-7, 0},
  }

  for i := 0; i < len(offsets); i++ {
    offset := offsets[i]

		targetFile := file + offset[0]
		targetRank := rank + offset[1]

    if targetFile < 0 || targetFile > 7 || targetRank < 0 || targetRank > 7 {
      continue
    }

		targetSquare := uint8(targetRank * 8 + targetFile)
    attacks |= board.Bitboard(1) << targetSquare

    if board.CheckBit(occupancy, targetSquare) {
      i = ((i / 7) + 1) * 7 - 1
    }
	}

	return  attacks
}


// Generate queen attack squares
func QueenAttacks(square uint8, occupancy board.Bitboard) board.Bitboard {
	/*
		Rules:
		Combination of rook and bishop
		it can't jump over pieces so if a file/rank/diagonal is blocked further then skip it
	*/
  return BishopAttacks(square, occupancy) | RookAttacks(square, occupancy)
}


// Generate king attack squares
func KingAttacks(square uint8) board.Bitboard {
	/*
		Rules:
		atk like a pawn but on any side
	*/
	var attacks board.Bitboard

	file := int(square % 8)
	rank := int(square / 8)

  offsets := [8][2]int{
    {0, 1},
    {0, -1},
    {1, 0},
    {-1, 0},
    {1, 1},
    {-1, 1},
    {1, -1},
    {-1, -1},
  }

  for _, offset := range offsets {
    targetFile := file + offset[0]
    targetRank := rank + offset[1]

    if targetFile >= 0 && targetFile < 8 && targetRank >= 0 && targetRank < 8 {
      targetSquare := targetRank*8 + targetFile
      attacks |= board.Bitboard(1) << targetSquare
    }
  }

  return attacks
}


// Check if a square is attacked by a given color.
func IsSquareAttacked(b *board.Board, square uint8, byColor board.Color) bool {
  occupancy := b.AllOccupancy()

  // Check pawn attacks.
  if PawnAttacks(square, byColor^1) & b.Pieces[byColor][board.Pawn] != 0 {
    return true
  }

  // Check knight attacks.
  if KnightAttacks(square) &b.Pieces[byColor][board.Knight] != 0 {
    return true
  }

  // Check bishop and queen attacks.
  bishopAttacks := BishopAttacks(square, occupancy)
  if bishopAttacks & (b.Pieces[byColor][board.Bishop] | b.Pieces[byColor][board.Queen]) != 0 {
    return true
  }

  // Check rook and queen attacks.
  rookAttacks := RookAttacks(square, occupancy)
  if rookAttacks & (b.Pieces[byColor][board.Rook] | b.Pieces[byColor][board.Queen]) != 0 {
    return true
  }

  // Check king attacks.
  if KingAttacks(square) & b.Pieces[byColor][board.King] != 0 {
    return true
  }

  return false
}