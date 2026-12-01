package src_components

import (
	"fmt"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

type Message struct {
	Author   string
	Initials string
	Time     string
	Body     string
	Replies  int
}

func ChatMessage(message Message) string {
	return elements.Div(constellation.WebComponent{
		Class: "message",
		Children: []any{
			elements.Span(constellation.WebComponent{Class: "avatar", Text: message.Initials}),
			elements.Div(constellation.WebComponent{
				Class: "message__body",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Class: "message__head",
						Children: []any{
							elements.Span(constellation.WebComponent{Class: "message__author", Text: message.Author}),
							elements.Span(constellation.WebComponent{Class: "message__time", Text: message.Time}),
						},
					}),
					elements.P(constellation.WebComponent{Class: "message__text", Text: message.Body}),
					replyLink(message.Replies),
				},
			}),
		},
	})
}

func replyLink(count int) string {
	if count <= 0 {
		return ""
	}

	label := fmt.Sprintf("%d replies", count)
	if count == 1 {
		label = "1 reply"
	}

	return elements.A(constellation.WebComponent{
		Class:      "message__replies",
		Attributes: map[string]string{"href": "#thread"},
		Text:       label,
	})
}
