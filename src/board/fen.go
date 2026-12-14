/**
 * @author: Parth Naik
 * FEN parsing and serialization
 * FEN (Forsyth-Edwards Notation) represents a chess position
 */

package board

import (
	"fmt"
	"strconv"
	"strings"
)

// parse a FEN string into a board position
func ParseFEN(fen string) (*Board, error) {
	fields := strings.Fields(fen)

	if len(fields) != 6 {
		return nil, fmt.Errorf("invalid FEN: expected 6 fields, got %d", len(fields))
	}

	b := &Board{
		EnPassant: -1,
	}

	// parse piece placement
	ranks := strings.Split(fields[0], "/")

	if len(ranks) != 8 {
		return nil, fmt.Errorf("invalid FEN: expected 8 ranks")
	}

	for rankIndex, rank := range ranks {
		file := uint8(0)
		rankNumber := uint8(7 - rankIndex)

		for _, char := range rank {
			if char >= '1' && char <= '8' {
				file += uint8(char - '0')

				if file > 8 {
					return nil, fmt.Errorf("invalid FEN: rank %d exceeds 8 files", 8-rankIndex)
				}

				continue
			}

			var piece Piece
			var color Color

			switch char {
			case 'P':
				piece, color = Pawn, White
			case 'N':
				piece, color = Knight, White
			case 'B':
				piece, color = Bishop, White
			case 'R':
				piece, color = Rook, White
			case 'Q':
				piece, color = Queen, White
			case 'K':
				piece, color = King, White
			case 'p':
				piece, color = Pawn, Black
			case 'n':
				piece, color = Knight, Black
			case 'b':
				piece, color = Bishop, Black
			case 'r':
				piece, color = Rook, Black
			case 'q':
				piece, color = Queen, Black
			case 'k':
				piece, color = King, Black
			default:
				return nil, fmt.Errorf("invalid FEN: unknown piece character %q", char)
			}

			if file >= 8 {
				return nil, fmt.Errorf("invalid FEN: rank %d exceeds 8 files", 8-rankIndex)
			}

			square := rankNumber*8 + file
			b.Pieces[color][piece] = SetBit(b.Pieces[color][piece], square)

			file++
		}

		if file != 8 {
			return nil, fmt.Errorf("invalid FEN: rank %d has %d files", 8-rankIndex, file)
		}
	}

	// parse side to move
	switch fields[1] {
	case "w":
		b.SideToMove = White
	case "b":
		b.SideToMove = Black
	default:
		return nil, fmt.Errorf("invalid FEN: invalid side to move %q", fields[1])
	}

	// parse castling rights
	if fields[2] != "-" {
		for _, char := range fields[2] {
			var right uint8

			switch char {
			case 'K':
				right = 1 << 0
			case 'Q':
				right = 1 << 1
			case 'k':
				right = 1 << 2
			case 'q':
				right = 1 << 3
			default:
				return nil, fmt.Errorf("invalid FEN: invalid castling right %q", char)
			}

			if b.CastlingRights&right != 0 {
				return nil, fmt.Errorf("invalid FEN: duplicate castling right %q", char)
			}

			b.CastlingRights |= right
		}
	}

	// parse en passant target square
	if fields[3] != "-" {
		if len(fields[3]) != 2 {
			return nil, fmt.Errorf("invalid FEN: invalid en passant square")
		}

		file := fields[3][0]
		rank := fields[3][1]

		if file < 'a' || file > 'h' {
			return nil, fmt.Errorf("invalid FEN: invalid en passant file")
		}

		expectedRank := byte('6')

		if b.SideToMove == Black {
			expectedRank = '3'
		}

		if rank != expectedRank {
			return nil, fmt.Errorf("invalid FEN: invalid en passant rank")
		}

		b.EnPassant = int8((rank-'1')*8 + (file - 'a'))
	}

	// parse halfmove clock
	halfMove, err := strconv.ParseUint(fields[4], 10, 16)

	if err != nil {
		return nil, fmt.Errorf("invalid FEN: invalid halfmove clock")
	}

	b.HalfMoveClock = uint16(halfMove)

	// parse fullmove counter
	fullMove, err := strconv.ParseUint(fields[5], 10, 16)

	if err != nil || fullMove == 0 {
		return nil, fmt.Errorf("invalid FEN: invalid fullmove counter")
	}

	b.FullMoveCounter = uint16(fullMove)

	return b, nil
}

// serialize a board position into FEN notation
func ToFEN(b *Board) string {
	var fen strings.Builder

	// serialize piece placement
	for rank := 7; rank >= 0; rank-- {
		empty := 0

		for file := 0; file < 8; file++ {
			square := uint8(rank*8 + file)

			var pieceChar byte
			occupied := false

			for color := White; color <= Black; color++ {
				for piece := Pawn; piece <= King; piece++ {
					if CheckBit(b.Pieces[color][piece], square) {
						pieceChar = pieceToChar(piece, color)
						occupied = true
						break
					}
				}

				if occupied {
					break
				}
			}

			if !occupied {
				empty++
				continue
			}

			if empty > 0 {
				fen.WriteString(strconv.Itoa(empty))
				empty = 0
			}

			fen.WriteByte(pieceChar)
		}

		if empty > 0 {
			fen.WriteString(strconv.Itoa(empty))
		}

		if rank > 0 {
			fen.WriteByte('/')
		}
	}

	// serialize side to move
	if b.SideToMove == White {
		fen.WriteString(" w ")
	} else {
		fen.WriteString(" b ")
	}

	// serialize castling rights
	if b.CastlingRights == 0 {
		fen.WriteString("-")
	} else {
		if b.CastlingRights&(1<<0) != 0 {
			fen.WriteByte('K')
		}

		if b.CastlingRights&(1<<1) != 0 {
			fen.WriteByte('Q')
		}

		if b.CastlingRights&(1<<2) != 0 {
			fen.WriteByte('k')
		}

		if b.CastlingRights&(1<<3) != 0 {
			fen.WriteByte('q')
		}
	}

	fen.WriteByte(' ')

	// serialize en passant square
	if b.EnPassant == -1 {
		fen.WriteByte('-')
	} else {
		fen.WriteByte(byte('a' + b.EnPassant%8))
		fen.WriteByte(byte('1' + b.EnPassant/8))
	}

	// serialize move counters
	fen.WriteByte(' ')
	fen.WriteString(strconv.Itoa(int(b.HalfMoveClock)))
	fen.WriteByte(' ')
	fen.WriteString(strconv.Itoa(int(b.FullMoveCounter)))

	return fen.String()
}

// convert a piece into its FEN character
func pieceToChar(piece Piece, color Color) byte {
	pieces := [6]byte{'p', 'n', 'b', 'r', 'q', 'k'}

	char := pieces[piece]

	if color == White {
		char -= 32
	}

	return char
}
