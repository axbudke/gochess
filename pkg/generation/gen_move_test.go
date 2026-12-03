package generation_test

import (
	"fmt"
	"testing"

	"gochess/pkg/generation"
	"gochess/pkg/notation/position"
	"gochess/pkg/notation/square"

	"github.com/stretchr/testify/require"
)

func TestGenerateSudoLegalMoves(t *testing.T) {
	tests := []struct {
		name string
		fen  position.FEN
	}{
		// {"startingPosition", position.StartingFEN},
		// {"oneMove", "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1"},
		{"castling", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQK2R w KQkq - 0 1"},
		// {"test1", "rnbqkbnr/2pppppp/8/1P6/1P6/p7/2PPPPPP/RNBQKBNR b KQkq - 0 5"},
		// {"test2", "rnbqkbnr/2pppppp/1P6/8/1P6/8/p1PPPPPP/RNBQKBNR b KQkq - 0 6"},
		// "rnbq1bnr/pppp1ppp/4k3/4p3/4P1Q1/4K3/PPPP1PPP/RNB2BNR b KQkq - 6 4"
	}
	for _, test := range tests {
		fmt.Println("Running test case:", test.name)

		// Create position
		fen := position.FEN(test.fen)
		position, err := position.NewPosition(fen)
		require.NoError(t, err)
		fmt.Println(position.AsciiString())

		// Generate moves
		moves := generation.GeneratePseudoLegalMoves(position)
		fmt.Printf("PseudoLegalMoves: %s\n", moves)
	}
}

func BenchmarkGenerateSudoLegalMoves(b *testing.B) {
	startingBoard, err := position.NewPosition(position.StartingFEN)
	require.NoError(b, err)
	b.Run("GenerateSudoLegalMoves", func(b *testing.B) {
		for n := 0; n < b.N; n++ {
			_ = generation.GeneratePseudoLegalMoves(startingBoard)
		}
	})
	b.Run("GenerateNoSlideMoves", func(b *testing.B) {
		for n := 0; n < b.N; n++ {
			_ = generation.GenerateNoSlideMoves(startingBoard, square.Square_b3, generation.KnightMovementPairs)
		}
	})
	b.Run("GenerateMove", func(b *testing.B) {
		for n := 0; n < b.N; n++ {
			_ = generation.GenerateMove(startingBoard, square.Square_a2, square.Square_a3)
		}
	})
}
