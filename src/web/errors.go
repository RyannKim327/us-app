package src_web

import (
	src_components "us-app/src/components"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func NotFound(r *constellation.Request) string {
	return errorPage(
		"404",
		"Page not found",
		"The page you're looking for doesn't exist. It may have moved, or the link is wrong.",
	)
}

func Forbidden(r *constellation.Request) string {
	return errorPage(
		"403",
		"Access denied",
		"You don't have permission to view this page. Sign in with an authorized account or return home.",
	)
}

func errorPage(code, title, message string) string {
	return elements.Div(constellation.WebComponent{
		Class: "site",
		Children: []any{
			src_components.Header(""),
			elements.Section(constellation.WebComponent{
				Class: "container status",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Children: []any{
							elements.Span(constellation.WebComponent{Class: "status__code", Text: "Error " + code}),
							elements.H1(constellation.WebComponent{Text: title}),
							elements.P(constellation.WebComponent{Text: message}),
							elements.Div(constellation.WebComponent{
								Class: "status__actions",
								Children: []any{
									elements.A(constellation.WebComponent{
										Class:      "button button-primary",
										Attributes: map[string]string{"href": "/"},
										Text:       "Back home",
									}),
									elements.A(constellation.WebComponent{
										Class:      "button button-secondary",
										Attributes: map[string]string{"href": "/app"},
										Text:       "Open the app",
									}),
								},
							}),
						},
					}),
				},
			}),
			src_components.Footer(),
		},
	})
}
