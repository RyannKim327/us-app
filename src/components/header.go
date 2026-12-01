package src_components

import (
	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

func Header(active string) string {
	return elements.Header(constellation.WebComponent{
		Class: "site-header",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "container site-header__inner",
				Children: []any{
					Brand("/"),
					elements.Nav(constellation.WebComponent{
						Class: "site-nav",
						Children: []any{
							navLink("/", "Product", active == "product"),
							navLink("/app", "Demo", active == "app"),
						},
					}),
					elements.Div(constellation.WebComponent{
						Class: "site-header__actions",
						Children: []any{
							ThemeToggle(),
							elements.A(constellation.WebComponent{
								Class:      "button button-primary button-sm",
								Attributes: map[string]string{"href": "/app"},
								Text:       "Open app",
							}),
						},
					}),
				},
			}),
		},
	})
}

func navLink(href, label string, current bool) string {
	attributes := map[string]string{"href": href}
	if current {
		attributes["aria-current"] = "page"
	}

	return elements.A(constellation.WebComponent{
		Attributes: attributes,
		Text:       label,
	})
}
