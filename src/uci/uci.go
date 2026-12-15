/**
 * @author: Parth Naik
 * UCI - universal chess interface
 * UCI protocol implementation
 * engine talks to UCI for GUI
 */

package uci

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"github.com/losthread/vanguard/src/board"
	"github.com/losthread/vanguard/src/moves"
	"github.com/losthread/vanguard/src/search"
)

func Run() {
	b := board.NewBoard()
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		command := strings.Fields(scanner.Text())

		if len(command) == 0 {
			continue
		}

		switch command[0] {
		case "uci":
			fmt.Println("id name Vanguard")
			fmt.Println("id author Parth Naik")
			fmt.Println("uciok")

		case "isready":
			fmt.Println("readyok")

		case "ucinewgame":
			b = board.NewBoard()

		case "position":
			nextBoard, err := setPosition(command[1:])

			if err != nil {
				fmt.Println("info string invalid position:", err)
				continue
			}

			b = nextBoard

		case "go":
			depth := 4

			for i := 1; i < len(command) - 1; i++ {
				if command[i] == "depth" {
					parsedDepth, err := strconv.Atoi(command[i + 1])

					if err == nil && parsedDepth > 0 {
						depth = parsedDepth
					}

					break
				}
			}

			bestMove, score := search.SearchBestMove(b, depth)

			if bestMove == nil {
				fmt.Println("bestmove 0000")
				continue
			}

			fmt.Printf("info depth %d score cp %d\n", depth, score)
			fmt.Println("bestmove", moveToUCI(bestMove))

		case "quit":
			return
		}

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "UCI input error:", err)
		}
	}
}

// load a position and apply its moves
func setPosition(command []string) (*board.Board, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("missing position")
	}

	var position *board.Board
	movesIndex := len(command)

	for i, token := range command {
		if token == "moves" {
			movesIndex = i
			break
		}
	}

	switch command[0] {
	case "startpos":
		position = board.NewBoard()

	case "fen":
		if movesIndex < 7 {
			return nil, fmt.Errorf("incomplete FEN")
		}

		fen := strings.Join(command[1:movesIndex], " ")

		parsed, err := board.ParseFEN(fen)

		if err != nil {
			return nil, err
		}

		position = parsed

	default:
		return nil, fmt.Errorf("unknown position type")
	}

	if movesIndex < len(command) {
		for _, uciMove := range command[movesIndex + 1:] {
			move, err := parseUCIMove(position, uciMove)

			if err != nil {
				return nil, err
			}

			moves.MakeMove(position, move)
		}
	}

	return position, nil
}

// convert a UCI move into a legal move
func parseUCIMove(b *board.Board, uciMove string) (*moves.Move, error) {
	if len(uciMove) != 4 && len(uciMove) != 5 {
		return nil, fmt.Errorf("invalid move: %s", uciMove)
	}

	from, err := parseSquare(uciMove[:2])

	if err != nil {
		return nil, err
	}

	to, err := parseSquare(uciMove[2:4])

	if err != nil {
		return nil, err
	}

	var promotion board.Piece
	hasPromotion := len(uciMove) == 5

	if hasPromotion {
		switch uciMove[4] {
			case 'q':
				promotion = board.Queen
			case 'r':
				promotion = board.Rook
			case 'b':
				promotion = board.Bishop
			case 'n':
				promotion = board.Knight
			default:
				return nil, fmt.Errorf("invalid promotion: %s", uciMove)
		}
	}

	legalMoves := moves.GenerateLegalMoves(b)

	for _, move := range legalMoves {
		if move.From != from || move.To != to {
			continue
		}

		isPromotion := move.Flags == moves.Promotion || move.Flags == moves.PromotionCapture

		if isPromotion {
			if hasPromotion && move.Promotion == promotion {
				return move, nil
			}

			continue
		}

		if !hasPromotion {
			return move, nil
		}
	}

	return nil, fmt.Errorf("illegal move: %s", uciMove)
}

// convert algebraic square notation into a square index
func parseSquare(square string) (uint8, error) {
	if len(square) != 2 {
		return 0, fmt.Errorf("invalid square: %s", square)
	}

	file := square[0] - 'a'
	rank := square[1] - '1'

	if file > 7 || rank > 7 {
		return 0, fmt.Errorf("invalid square: %s", square)
	}

	return rank*8 + file, nil
}

// convert a move into UCI notation
func moveToUCI(move *moves.Move) string {
	result := squareToUCI(move.From) + squareToUCI(move.To)

	// no breaks as only one of them will occur
	if move.Flags == moves.Promotion || move.Flags == moves.PromotionCapture {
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
func squareToUCI(square uint8) string {
	file := byte('a' + square%8)
	rank := byte('1' + square/8)

	return string([]byte{file, rank})
}
