/**
 * @author: Parth Naik
 * Move generation module
 * Mainly has 2 types pseudo-legal and legal w.r.t chess rules
 * Pseudo legal is where moves follow piece move rules but not situations like:
 * if they'll leave the king in check
 * Legal is where strictly legal chess moves are generated
 *
 * Here we will first generate all pseudo legal moves
 * Then filter to get the legal moves
 */

package moves

import "github.com/losthread/vanguard/src/board"

// move flags.
const (
  QuietMove uint8 = iota
  Capture
  DoublePawnPush
  EnPassant
  KingsideCastle
  QueensideCastle
  Promotion
  PromotionCapture
)

type Move struct {
  From uint8 // src square
  To uint8 // dest square
  Piece board.Piece // which piece
  Promotion board.Piece // promoted to which piece
  Flags uint8 // move type
}

// all 4 possible pawn promotions.
func addPromotions(moves *[]*Move, from, to uint8, capture bool) {
  flags := Promotion

  if capture {
    flags = PromotionCapture
  }

  for _, piece := range []board.Piece{
    board.Queen,
    board.Rook,
    board.Bishop,
    board.Knight,
  } {
    *moves = append(*moves, &Move{
      From: from,
      To: to,
      Piece: board.Pawn,
      Promotion: piece,
      Flags: flags,
    })
  }
}

/* Move Generation */

// Generate pawn moves
func GeneratePawnMoves(b *board.Board) []*Move {
  var moves []*Move

  color := b.SideToMove
  enemyColor := color ^ 1

  ownOccupancy := b.Occupancy(color)
  enemyOccupancy := b.Occupancy(enemyColor)
  enemyKing := b.Pieces[enemyColor][board.King]

  direction := 8
  startingRank := 1
  promotionRank := 7

  if color == board.Black {
    direction = -8
    startingRank = 6
    promotionRank = 0
  }

  for square := uint8(0); square < 64; square++ {
    if !board.CheckBit(b.Pieces[color][board.Pawn], square) {
      continue
    }

    file := int(square % 8)
    rank := int(square / 8)

    // single pawn push
    target := int(square) + direction

    if target >= 0 && target < 64 {
      targetSquare := uint8(target)

      if !board.CheckBit(ownOccupancy|enemyOccupancy, targetSquare) {
        targetRank := target / 8

        if targetRank == promotionRank {
          addPromotions(&moves, square, targetSquare, false)
        } else {
          moves = append(moves, &Move{
            From: square,
            To: targetSquare,
            Piece: board.Pawn,
            Flags: QuietMove,
          })

          // double pawn push
          if rank == startingRank {
            doubleSquare := uint8(target + direction)

            if !board.CheckBit(ownOccupancy|enemyOccupancy, doubleSquare) {
              moves = append(moves, &Move{
                From: square,
                To: doubleSquare,
                Piece: board.Pawn,
                Flags: DoublePawnPush,
              })
            }
          }
        }
      }
    }

    // pawn captures and en passant
    for _, fileOffset := range []int{-1, 1} {
      targetFile := file + fileOffset
      targetRank := rank

      if color == board.White {
        targetRank++
      } else {
        targetRank--
      }

      if targetFile < 0 || targetFile > 7 || targetRank < 0 || targetRank > 7 {
        continue
      }

      targetSquare := uint8(targetRank*8 + targetFile)

      // normal capture
      if board.CheckBit(enemyOccupancy, targetSquare) &&
        !board.CheckBit(enemyKing, targetSquare) {

        if targetRank == promotionRank {
          addPromotions(&moves, square, targetSquare, true)
        } else {
          moves = append(moves, &Move{
            From: square,
            To: targetSquare,
            Piece: board.Pawn,
            Flags: Capture,
          })
        }
      }

      // en passant
      if b.EnPassant >= 0 && b.EnPassant < 64 &&
        uint8(b.EnPassant) == targetSquare {

        capturedSquare := int(targetSquare) - direction

        if capturedSquare >= 0 && capturedSquare < 64 &&
          board.CheckBit(b.Pieces[enemyColor][board.Pawn], uint8(capturedSquare)) {

          moves = append(moves, &Move{
            From: square,
            To: targetSquare,
            Piece: board.Pawn,
            Flags: EnPassant,
          })
        }
      }
    }
  }

  return moves
}

// Generate moves using an attack bitboard
func generatePieceMoves(b *board.Board, piece board.Piece, attackFunc func(uint8, board.Bitboard) board.Bitboard) []*Move {
  var moves []*Move

  color := b.SideToMove
  enemyColor := color ^ 1

  ownOccupancy := b.Occupancy(color)
  enemyOccupancy := b.Occupancy(enemyColor)
  enemyKing := b.Pieces[enemyColor][board.King]
  occupancy := b.AllOccupancy()

  for square := uint8(0); square < 64; square++ {
    if !board.CheckBit(b.Pieces[color][piece], square) {
      continue
    }

    attacks := attackFunc(square, occupancy) &^ ownOccupancy &^ enemyKing

    for target := uint8(0); target < 64; target++ {
      if !board.CheckBit(attacks, target) {
        continue
      }

      flags := QuietMove

      if board.CheckBit(enemyOccupancy, target) {
        flags = Capture
      }

      moves = append(moves, &Move{
        From: square,
        To: target,
        Piece: piece,
        Flags: flags,
      })
    }
  }

  return moves
}

// Generate knight moves
func GenerateKnightMoves(b *board.Board) []*Move {
  return generatePieceMoves(b, board.Knight, func(square uint8, _ board.Bitboard) board.Bitboard {return KnightAttacks(square)})
}

// Generate bishop moves
func GenerateBishopMoves(b *board.Board) []*Move {
  return generatePieceMoves(b, board.Bishop, BishopAttacks)
}

// Generate rook moves
func GenerateRookMoves(b *board.Board) []*Move {
  return generatePieceMoves(b, board.Rook, RookAttacks)
}

// Generate queen moves
func GenerateQueenMoves(b *board.Board) []*Move {
  return generatePieceMoves(b, board.Queen, QueenAttacks)
}

// Generate king moves
func GenerateKingMoves(b *board.Board) []*Move {
  moves := generatePieceMoves(b, board.King, func(square uint8, _ board.Bitboard) board.Bitboard {return KingAttacks(square)})

  color := b.SideToMove
  enemyColor := color ^ 1

  // White king starts on e1 (square/bit 4)
  // Black king starts on e8 (square/bit 60.
  kingSquare := uint8(4)

  kingsideRight := uint8(1 << 0)
  queensideRight := uint8(1 << 1)

  if color == board.Black {
    kingSquare = 60
    kingsideRight = 1 << 2
    queensideRight = 1 << 3
  }

  // The king must be on its starting square
  if !board.CheckBit(b.Pieces[color][board.King], kingSquare) {
    return moves
  }

  // The king cannot castle while in check
  if IsSquareAttacked(b, kingSquare, enemyColor) {
    return moves
  }

  // Kingside castling
  if b.CastlingRights&kingsideRight != 0 {
    if !board.CheckBit(b.AllOccupancy(), kingSquare+1) &&
      !board.CheckBit(b.AllOccupancy(), kingSquare+2) &&
      board.CheckBit(b.Pieces[color][board.Rook], kingSquare+3) &&
      !IsSquareAttacked(b, kingSquare+1, enemyColor) &&
      !IsSquareAttacked(b, kingSquare+2, enemyColor) {

      moves = append(moves, &Move{
        From: kingSquare,
        To: kingSquare + 2,
        Piece: board.King,
        Flags: KingsideCastle,
      })
    }
  }

  // Queenside castling
  if b.CastlingRights&queensideRight != 0 {
    if !board.CheckBit(b.AllOccupancy(), kingSquare-1) &&
      !board.CheckBit(b.AllOccupancy(), kingSquare-2) &&
      !board.CheckBit(b.AllOccupancy(), kingSquare-3) &&
      board.CheckBit(b.Pieces[color][board.Rook], kingSquare-4) &&
      !IsSquareAttacked(b, kingSquare-1, enemyColor) &&
      !IsSquareAttacked(b, kingSquare-2, enemyColor) {

      moves = append(moves, &Move{
        From: kingSquare,
        To: kingSquare - 2,
        Piece: board.King,
        Flags: QueensideCastle,
      })
    }
  }

  return moves
}