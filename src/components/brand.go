package src_components

import (
	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const brandMark = `<svg class="brand__mark" viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true" focusable="false">
  <rect width="32" height="32" rx="8" fill="#2563eb"/>
  <path d="M9 12h14M9 17h8" stroke="#ffffff" stroke-width="2.2" stroke-linecap="round"/>
  <path d="M14 22h4" stroke="#ffffff" stroke-width="2.2" stroke-linecap="round"/>
  <circle cx="21" cy="22" r="2.5" fill="#ffffff"/>
</svg>`

func Brand(href string) string {
	return elements.A(constellation.WebComponent{
		Class:      "brand",
		Attributes: map[string]string{"href": href, "aria-label": "us-app home"},
		Children:   []any{brandMark, elements.Span(constellation.WebComponent{Text: "us-app"})},
	})
}
