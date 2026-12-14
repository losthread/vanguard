/**
 * @author: Parth Naik
 * Perft tests
 */

package moves

import (
	"testing"

	"github.com/losthread/vanguard/src/board"
)

// test perft counts from the starting position
func TestPerftStartingPosition(t *testing.T) {
	b := board.NewBoard()

	tests := []struct {
		depth    int
		expected uint64
	}{
		{1, 20},
		{2, 400},
		{3, 8902},
		{4, 197281},
	}

	for _, test := range tests {
		t.Run(string(rune('0'+test.depth)), func(t *testing.T) {
			nodes := Perft(b, test.depth)

			if nodes != test.expected {
				t.Errorf(
					"depth %d: expected %d nodes, got %d",
					test.depth,
					test.expected,
					nodes,
				)
			}
		})
	}
}

// test perft at depth zero
func TestPerftDepthZero(t *testing.T) {
	b := board.NewBoard()

	nodes := Perft(b, 0)

	if nodes != 1 {
		t.Errorf("expected 1 node, got %d", nodes)
	}
}

// test perft divide func
func TestPerftDivideStartingPosition(t *testing.T) {
	b := board.NewBoard()

	results := PerftDivide(b, 3)

	expected := map[string]uint64{
		"a2a3": 380,
		"a2a4": 420,
		"b2b3": 420,
		"b2b4": 421,
		"c2c3": 420,
		"c2c4": 441,
		"d2d3": 539,
		"d2d4": 560,
		"e2e3": 599,
		"e2e4": 600,
		"f2f3": 380,
		"f2f4": 401,
		"g2g3": 420,
		"g2g4": 421,
		"h2h3": 380,
		"h2h4": 420,
		"b1a3": 400,
		"b1c3": 440,
		"g1f3": 440,
		"g1h3": 400,
	}

	if len(results) != len(expected) {
		t.Fatalf("expected %d root moves, got %d", len(expected), len(results))
	}

	var total uint64

	for move, expectedNodes := range expected {
		nodes, exists := results[move]

		if !exists {
			t.Errorf("missing move %s", move)
			continue
		}

		if nodes != expectedNodes {
			t.Errorf("%s: expected %d nodes, got %d", move, expectedNodes, nodes)
		}

		total += nodes
	}

	if total != 8902 {
		t.Errorf("expected total of 8902 nodes, got %d", total)
	}
}

// test perft against standard chess positions
func TestPerftStandardPositions(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		expected []uint64
	}{
		{
			name:     "kiwipete",
			fen:      "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
			expected: []uint64{48, 2039, 97862},
		},
		{
			name:     "position_3",
			fen:      "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
			expected: []uint64{14, 191, 2812},
		},
		{
			name:     "position_4",
			fen:      "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
			expected: []uint64{6, 264, 9467},
		},
		{
			name:     "position_5",
			fen:      "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
			expected: []uint64{44, 1486, 62379},
		},
		{
			name:     "position_6",
			fen:      "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10",
			expected: []uint64{46, 2079, 89890},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			b, err := board.ParseFEN(test.fen)

			if err != nil {
				t.Fatalf("failed to parse FEN: %v", err)
			}

			for depth, expected := range test.expected {
				depth++

				nodes := Perft(b, depth)

				if nodes != expected {
					t.Errorf(
						"depth %d: expected %d nodes, got %d",
						depth,
						expected,
						nodes,
					)
				}
			}
		})
	}
}
