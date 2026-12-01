package src_web

import (
	src_components "us-app/src/components"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
	"github.com/RyannKim327/constellation/middleware"
)

var Index = constellation.Endpoint{
	Path:       "/",
	Method:     constellation.GET,
	Permission: constellation.Unauthenticated,
	Title:      "us-app — chat that threads",
	Meta: []middleware.Metadata{
		{
			Name:    middleware.DESCRIPTION,
			Content: "us-app blends a fast messenger with forum-style threads so conversations stay focused and easy to follow.",
		},
	},
	Handler: constellation.HandlerSetup{
		Web: index,
	},
}

func index(r *constellation.Request) string {
	return elements.Div(constellation.WebComponent{
		Class: "site",
		Children: []any{
			src_components.Header("product"),
			hero(),
			features(),
			src_components.Footer(),
		},
	})
}

func hero() string {
	return elements.Section(constellation.WebComponent{
		Class: "container hero",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "hero__copy",
				Children: []any{
					elements.P(constellation.WebComponent{Class: "eyebrow", Text: "Messenger + forum"}),
					elements.H1(constellation.WebComponent{
						Class: "hero__title",
						Children: []any{
							elements.Span(constellation.WebComponent{Text: "Chat freely."}),
							elements.Br(constellation.WebComponent{}),
							elements.Span(constellation.WebComponent{Class: "hero__accent", Text: "Thread deeply."}),
						},
					}),
					elements.P(constellation.WebComponent{
						Class: "hero__lead",
						Text:  "us-app keeps conversations fast like a messenger and organized like a forum. Reply to any message to start a focused thread without losing the main feed.",
					}),
					elements.Div(constellation.WebComponent{
						Class: "hero__actions",
						Children: []any{
							elements.A(constellation.WebComponent{
								Class:      "button button-primary",
								Attributes: map[string]string{"href": "/app"},
								Text:       "Open the app",
							}),
							elements.A(constellation.WebComponent{
								Class:      "button button-secondary",
								Attributes: map[string]string{"href": "#how"},
								Text:       "See how it works",
							}),
						},
					}),
					elements.P(constellation.WebComponent{
						Class: "hero__note",
						Text:  "Root messages stay clean. Replies live in their own threads.",
					}),
				},
			}),
			previewCard(),
		},
	})
}

func previewCard() string {
	return elements.Div(constellation.WebComponent{
		Class: "preview",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "preview__bar",
				Children: []any{
					elements.Span(constellation.WebComponent{Class: "preview__dot"}),
					elements.Span(constellation.WebComponent{Class: "preview__title", Text: "# general"}),
					elements.Span(constellation.WebComponent{Class: "preview__badge", Text: "thread open"}),
				},
			}),
			elements.Div(constellation.WebComponent{
				Class: "preview__feed",
				Children: []any{
					src_components.ChatMessage(src_components.Message{
						Author:   "Maya",
						Initials: "M",
						Time:     "09:41",
						Body:     "Pushed the new onboarding copy. The second screen needs a shorter headline.",
						Replies:  2,
					}),
					src_components.ChatMessage(src_components.Message{
						Author:   "Theo",
						Initials: "T",
						Time:     "09:43",
						Body:     "Looks good. I replied in the thread with two options.",
					}),
					elements.Div(constellation.WebComponent{
						Class: "preview__thread",
						Children: []any{
							elements.Span(constellation.WebComponent{Class: "preview__thread-label", Text: "Thread · 2 replies"}),
							src_components.ChatMessage(src_components.Message{
								Author:   "Maya",
								Initials: "M",
								Time:     "09:44",
								Body:     "Option B is clearer. It says what happens next.",
							}),
							src_components.ChatMessage(src_components.Message{
								Author:   "Theo",
								Initials: "T",
								Time:     "09:45",
								Body:     "Agreed — shipping B.",
							}),
						},
					}),
				},
			}),
		},
	})
}

func features() string {
	return elements.Section(constellation.WebComponent{
		Class:      "container features",
		Attributes: map[string]string{"id": "how"},
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class: "section-head",
				Children: []any{
					elements.H2(constellation.WebComponent{Text: "Built for conversations that go somewhere"}),
					elements.P(constellation.WebComponent{
						Text: "Start with the feed, open a thread only when it helps. The structure stays out of the way until you need it.",
					}),
				},
			}),
			elements.Div(constellation.WebComponent{
				Class: "features__grid",
				Children: []any{
					feature(
						"Fast like a messenger",
						"Send, reply, and move on. The feed only loads root messages, so it stays quick as a channel grows.",
					),
					feature(
						"Threads that stay readable",
						"Open a reply to see the full discussion. The parent stays pinned and replies stay in order.",
					),
					feature(
						"Channels with a purpose",
						"Keep teams, topics, and projects separate. Public channels make everything easy to find.",
					),
				},
			}),
		},
	})
}

func feature(title, body string) string {
	return elements.Article(constellation.WebComponent{
		Class: "feature",
		Children: []any{
			elements.Div(constellation.WebComponent{Class: "feature__rule"}),
			elements.H3(constellation.WebComponent{Text: title}),
			elements.P(constellation.WebComponent{Text: body}),
		},
	})
}
