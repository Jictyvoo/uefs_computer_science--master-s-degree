package reviewer

import (
	"context"
	"fmt"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

func (run *session) ask(ctx context.Context, question Question) (any, error) {
	switch question.Kind {
	case KindChoice:
		return run.askChoice(ctx, question)
	case KindYesNo:
		return run.askYesNo(ctx, question)
	default:
		return run.askText(ctx, question)
	}
}

func skipHint(question Question) string {
	if question.Optional {
		return " (Enter to skip)"
	}
	return ""
}

func (run *session) askText(ctx context.Context, question Question) (any, error) {
	for {
		run.say(question.Label + skipHint(question) + ": ")
		line, err := run.readLine(ctx)
		if err != nil {
			return nil, err
		}
		if line == "" && question.Optional {
			return nil, nil
		}
		if line != "" {
			return line, nil
		}
		run.say("an answer is required\n")
	}
}

func (run *session) askChoice(ctx context.Context, question Question) (any, error) {
	run.say(question.Label + skipHint(question) + "\n")
	for idx, choice := range question.Choices {
		run.say(fmt.Sprintf("  %d) %s\n", idx+1, choice.Label))
	}
	for {
		run.say("> ")
		line, err := run.readLine(ctx)
		if err != nil {
			return nil, err
		}
		if line == "" && question.Optional {
			return nil, nil
		}
		number, convErr := strconv.Atoi(line)
		if convErr == nil && number >= 1 && number <= len(question.Choices) {
			return question.Choices[number-1].Value, nil
		}
		run.say(fmt.Sprintf("choose a number from 1 to %d\n", len(question.Choices)))
	}
}

func (run *session) askYesNo(ctx context.Context, question Question) (any, error) {
	for {
		run.say(question.Label + " [s/n]" + skipHint(question) + ": ")
		line, err := run.readLine(ctx)
		if err != nil {
			return nil, err
		}
		switch textkey.Fold(line) {
		case "s", "y", "sim", "yes":
			return true, nil
		case "n", "nao", "no":
			return false, nil
		case "":
			if question.Optional {
				return nil, nil
			}
		}
		run.say("answer s or n\n")
	}
}
