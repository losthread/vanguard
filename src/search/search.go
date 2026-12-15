/**
 * @author: Parth Naik
 * negamax search alpha beta pruning to the make engine choose next moves
 */

package search

import (
	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
)

const (
	Infinity int = 1000000
	MateScore int = 100000
)

// find the best move for current position
func SearchBestMove(b *board.Board, depth int) (*moves.Move, int) {
	if b == nil {
		return nil, 0
	}

	if depth <= 0 {
		return nil, EvaluatePosition(b)
	}

	legalMoves := moves.GenerateLegalMoves(b)
	orderMoves(b, legalMoves)

	if len(legalMoves) == 0 {
		if isInCheck(b) {
			return nil, -MateScore
		}

		return nil, 0
	}

	bestMove := legalMoves[0]
	bestScore := -Infinity

	for currentDepth := 1; currentDepth <= depth; currentDepth++ {
		iterationBestMove := bestMove
		iterationBestScore := -Infinity

		alpha := -Infinity
		beta := Infinity

		for _, move := range legalMoves {
			nextBoard := *b
			moves.MakeMove(&nextBoard, move)

			score := -negamax(&nextBoard, currentDepth - 1, -beta, -alpha, 1)

			if score > iterationBestScore {
				iterationBestScore = score
				iterationBestMove = move
			}

			if score > alpha {
				alpha = score
			}
		}

		bestMove = iterationBestMove
		bestScore = iterationBestScore
	}

	return bestMove, bestScore
}

// negamax search with alpha-beta pruning
func negamax(b *board.Board, depth, alpha, beta, ply int) int {
	if depth <= 0 {
		return quiescence(b, alpha, beta)
	}

	legalMoves := moves.GenerateLegalMoves(b)
	orderMoves(b, legalMoves)

	if len(legalMoves) == 0 {
		if isInCheck(b) {
			return -MateScore + ply
		}

		return 0
	}

	bestScore := -Infinity

	for _, move := range legalMoves {
		nextBoard := *b
		moves.MakeMove(&nextBoard, move)

		score := -negamax(&nextBoard, depth - 1, -beta, -alpha, ply + 1)

		if score > bestScore {
			bestScore = score
		}

		if score > alpha {
			alpha = score
		}

		if alpha >= beta {
			break
		}
	}

	return bestScore
}

// check if side to move is in check
func isInCheck(b *board.Board) bool {
	king := b.Pieces[b.SideToMove][board.King]

	if king == 0 {
		return false
	}

	square := uint8(0)

	for !board.CheckBit(king, square) {
		square++
	}

	opponent := board.White

	if b.SideToMove == board.White {
		opponent = board.Black
	}

	return moves.IsSquareAttacked(b, square, opponent)
}
