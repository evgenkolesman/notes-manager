// Package agent lets a language model work with the notes through tools.
//
// The loop: send the conversation to the model; it answers with text (done) or with the tools it wants
// to be run; run them, add the results to the conversation and ask again.
package agent

import (
	"context"
	"log"
	"strings"
)

const system = "You are a notes assistant. Reply briefly, in the user's language, using only tool results. " +
	"Take note IDs from list_notes."

// maxSteps stops a model that keeps calling tools and never answers.
const maxSteps = 5

const gaveUp = "не получилось за отведённые шаги"

type Agent struct {
	model Model
	notes Notes
}

func New(model Model, notes Notes) *Agent {
	return &Agent{model: model, notes: notes}
}

// writtenCall reports a tool call that came as plain text: the server now and then fails to read one
// (seen with qwen on llama.cpp). It is not an answer for the user.
func writtenCall(content string) bool {
	return strings.HasSuffix(strings.TrimSpace(content), "</tool_call>")
}

// Run answers one question, letting the model use the tools within maxSteps.
func (a *Agent) Run(ctx context.Context, question string) (string, error) {
	tag := boundary()
	messages := []Message{
		{Role: "system", Content: systemPrompt(tag)},
		{Role: "user", Content: question},
	}
	for range maxSteps {
		reply, err := a.model.Ask(ctx, messages, tools)
		if err != nil {
			return "", err
		}
		if len(reply.ToolCalls) == 0 {
			if writtenCall(reply.Content) { // costs a step, so it cannot go on forever
				log.Println("the model wrote a tool call as text, asking again")
				continue
			}
			return reply.Content, nil
		}
		messages = append(messages, reply)
		for _, call := range reply.ToolCalls {
			log.Printf("tool %s(%s)", call.Function.Name, call.Function.Arguments)
			result, err := a.runTool(ctx, call)
			if err != nil {
				return "", err
			}
			messages = append(messages, Message{Role: "tool", ToolCallID: call.ID, Content: wrap(tag, result)})
		}
	}
	return gaveUp, nil
}
