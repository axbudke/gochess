package game

import (
	"fmt"
	"gochess/pkg/evaluation"
	"gochess/pkg/generation"
	"gochess/pkg/notation/position"

	"github.com/manifoldco/promptui"
)

func GameLoop() {
	boardPosition, err := position.NewPosition(position.StartingFEN)
	if err != nil {
		fmt.Println("invalid starting position")
		return
	}

	for {
		// Display position
		fmt.Println(boardPosition.AsciiString())

		// Display evaluation
		fmt.Println("Evaluation:", evaluation.Evaluate(boardPosition))

		// Display Moves
		moves := generation.GenerateMoves(boardPosition)
		fmt.Println("Legal Moves:", moves)

		// Select Move
		sel := promptui.Select{
			Label: "Move?",
			Items: moves,
		}
		i, _, err := sel.Run()
		if err == promptui.ErrInterrupt {
			break
		} else if err != nil {
			fmt.Println("select failed: ", err)
			continue
		}

		// Make Move
		boardPosition = generation.MakeMove(boardPosition, *moves[i])
	}
}
