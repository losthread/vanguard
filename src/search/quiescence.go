/**
 * @author: Parth Naik
 * extends search through tactical positions until a quiet position is reached
 */

package search

import (
	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
)

// quiescence search to evaluate quiet positions
func quiescence(b *board.Board, alpha, beta int) int {
	standPat := EvaluatePosition(b)

	if standPat >= beta {
		return beta
	}

	if standPat > alpha {
		alpha = standPat
	}

	legalMoves := moves.GenerateLegalMoves(b)
	orderMoves(b, legalMoves)

	for _, move := range legalMoves {
		if move.Flags != moves.Capture &&
			move.Flags != moves.PromotionCapture &&
			move.Flags != moves.EnPassant &&
			move.Flags != moves.Promotion {
			continue
		}

		nextBoard := *b
		moves.MakeMove(&nextBoard, move)

		score := -quiescence(&nextBoard, -beta, -alpha)

		if score >= beta {
			return beta
		}

		if score > alpha {
			alpha = score
		}
	}

	return alpha
}
