package src_components

import (
	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func Footer() string {
	return elements.Footer(constellation.WebComponent{
		Class: "site-footer",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "container site-footer__inner",
				Children: []any{
					elements.Span(constellation.WebComponent{Text: "us-app — chat that threads."}),
					elements.Span(constellation.WebComponent{Text: "Go · Constellation · Tailwind CSS"}),
				},
			}),
			ThemeScript(),
		},
	})
}
