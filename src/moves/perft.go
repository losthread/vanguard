/**
 * @author: Parth Naik
 * Perft implementation
 * Counts the number of legal positions reachable at a given depth
 */

package moves

import "github.com/losthread/vanguard/src/board"

// count legal positions recursively
func Perft(b *board.Board, depth int) uint64 {
	if depth == 0 {
		return 1
	}

	if depth < 0 {
		return 0
	}

	legalMoves := GenerateLegalMoves(b)

	var nodes uint64

	for _, move := range legalMoves {
		nextBoard := *b

		makeMove(&nextBoard, move)

		nodes += Perft(&nextBoard, depth-1)
	}

	return nodes
}

// divide perft counts by root move
func PerftDivide(b *board.Board, depth int) map[string]uint64 {
	results := make(map[string]uint64)

	if depth <= 0 {
		return results
	}

	legalMoves := GenerateLegalMoves(b)

	for _, move := range legalMoves {
		nextBoard := *b

		makeMove(&nextBoard, move)

		results[MoveToString(move)] = Perft(&nextBoard, depth-1)
	}

	return results
}

// convert a move into coordinate notation
func MoveToString(move *Move) string {
	from := squareToString(move.From)
	to := squareToString(move.To)

	result := from + to

	if move.Flags == Promotion || move.Flags == PromotionCapture {
		switch move.Promotion {
		case board.Queen:
			result += "q"
		case board.Rook:
			result += "r"
		case board.Bishop:
			result += "b"
		case board.Knight:
			result += "n"
		}
	}

	return result
}

// convert a square index into algebraic notation
func squareToString(square uint8) string {
	file := square % 8
	rank := square / 8

	return string(rune('a'+file)) + string(rune('1'+rank))
}
