package src_web

import (
	src_components "us-app/src/components"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
	"github.com/RyannKim327/constellation/middleware"
)

var App = constellation.Endpoint{
	Path:       "/app",
	Method:     constellation.GET,
	Permission: constellation.Unauthenticated,
	Title:      "Channels — us-app",
	Meta: []middleware.Metadata{
		{Name: middleware.DESCRIPTION, Content: "A preview of the us-app channel view: root messages in the feed, replies in a side thread."},
	},
	Handler: constellation.HandlerSetup{
		Web: appPage,
	},
}

func appPage(r *constellation.Request) string {
	return elements.Div(constellation.WebComponent{
		Class: "app",
		Children: []any{
			appSidebar(),
			appFeed(),
			appThread(),
			src_components.ThemeScript(),
		},
	})
}

func appSidebar() string {
	return elements.Aside(constellation.WebComponent{
		Class: "app-sidebar",
		Children: []any{
			elements.Div(constellation.WebComponent{
				Class:    "app-sidebar__top",
				Children: []any{src_components.Brand("/")},
			}),
			elements.Div(constellation.WebComponent{
				Class: "app-sidebar__section",
				Children: []any{
					elements.P(constellation.WebComponent{Class: "app-sidebar__label", Text: "Channels"}),
					elements.Ul(constellation.WebComponent{
						Class: "channel-list",
						Children: []any{
							channelLink("general", true),
							channelLink("design", false),
							channelLink("ship-log", false),
							channelLink("random", false),
						},
					}),
				},
			}),
			elements.Div(constellation.WebComponent{
				Class: "app-sidebar__user",
				Children: []any{
					elements.Span(constellation.WebComponent{Class: "avatar", Text: "RK"}),
					elements.Div(constellation.WebComponent{
						Children: []any{
							elements.Span(constellation.WebComponent{Class: "app-sidebar__user-name", Text: "Ryann Kim"}),
							elements.Span(constellation.WebComponent{Class: "app-sidebar__user-status", Text: "Online"}),
						},
					}),
				},
			}),
		},
	})
}

func channelLink(name string, active bool) string {
	attributes := map[string]string{"href": "/app"}
	if active {
		attributes["aria-current"] = "page"
	}

	return elements.Li(constellation.WebComponent{
		Children: []any{
			elements.A(constellation.WebComponent{
				Class:      "channel",
				Attributes: attributes,
				Children: []any{
					elements.Span(constellation.WebComponent{Class: "channel__hash", Text: "#"}),
					elements.Span(constellation.WebComponent{Text: name}),
				},
			}),
		},
	})
}

func appFeed() string {
	return elements.Section(constellation.WebComponent{
		Class: "app-main",
		Children: []any{
			elements.Header(constellation.WebComponent{
				Class: "app-bar",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Children: []any{
							elements.H1(constellation.WebComponent{Text: "# general"}),
							elements.P(constellation.WebComponent{Class: "app-bar__sub", Text: "Open discussion for the whole team"}),
						},
					}),
					elements.Div(constellation.WebComponent{
						Class: "app-bar__actions",
						Children: []any{
							src_components.ThemeToggle(),
							elements.A(constellation.WebComponent{
								Class:      "button button-secondary button-sm",
								Attributes: map[string]string{"href": "/"},
								Text:       "Home",
							}),
						},
					}),
				},
			}),
			elements.Div(constellation.WebComponent{
				Class: "app-feed",
				Children: []any{
					src_components.ChatMessage(src_components.Message{
						Author:   "Maya Chen",
						Initials: "MC",
						Time:     "09:41",
						Body:     "Morning. I opened a thread for the onboarding copy so we don't bury the main feed.",
						Replies:  2,
					}),
					src_components.ChatMessage(src_components.Message{
						Author:   "Theo Alvarez",
						Initials: "TA",
						Time:     "09:43",
						Body:     "Perfect. I'll drop the two headline options in there.",
					}),
					src_components.ChatMessage(src_components.Message{
						Author:   "Ryann Kim",
						Initials: "RK",
						Time:     "09:47",
						Body:     "Channels are set up: #general, #design, and #ship-log. Invite whoever needs them.",
					}),
				},
			}),
			composer("Message #general", false),
		},
	})
}

func appThread() string {
	return elements.Aside(constellation.WebComponent{
		Class:      "app-thread",
		Attributes: map[string]string{"id": "thread"},
		Children: []any{
			elements.Header(constellation.WebComponent{
				Class: "thread-head",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Children: []any{
							elements.H2(constellation.WebComponent{Class: "thread-head__title", Text: "Thread"}),
							elements.P(constellation.WebComponent{Class: "thread-head__sub", Text: "2 replies"}),
						},
					}),
					elements.A(constellation.WebComponent{
						Class:      "thread-head__close",
						Attributes: map[string]string{"href": "/app"},
						Text:       "Close",
					}),
				},
			}),
			elements.Div(constellation.WebComponent{
				Class: "thread-body",
				Children: []any{
					elements.Div(constellation.WebComponent{
						Class: "thread-parent",
						Children: []any{
							src_components.ChatMessage(src_components.Message{
								Author:   "Maya Chen",
								Initials: "MC",
								Time:     "09:41",
								Body:     "Morning. I opened a thread for the onboarding copy so we don't bury the main feed.",
							}),
						},
					}),
					elements.Hr(constellation.WebComponent{Class: "thread-divider"}),
					src_components.ChatMessage(src_components.Message{
						Author:   "Theo Alvarez",
						Initials: "TA",
						Time:     "09:44",
						Body:     "Option A: \"Start simple.\" Option B: \"Set up your space.\"",
					}),
					src_components.ChatMessage(src_components.Message{
						Author:   "Maya Chen",
						Initials: "MC",
						Time:     "09:45",
						Body:     "Option B. It tells people what happens next.",
					}),
				},
			}),
			composer("Reply in thread", true),
		},
	})
}

func composer(placeholder string, threaded bool) string {
	class := "composer"
	if threaded {
		class = "composer composer--thread"
	}

	return elements.Div(constellation.WebComponent{
		Class: class,
		Children: []any{
			elements.Input(constellation.WebComponent{
				Class: "composer__input",
				Attributes: map[string]string{
					"type":         "text",
					"name":         "message",
					"placeholder":  placeholder,
					"autocomplete": "off",
					"aria-label":   placeholder,
				},
			}),
			elements.Button(constellation.WebComponent{
				Class:      "button button-primary",
				Attributes: map[string]string{"type": "button"},
				Text:       "Send",
			}),
		},
	})
}
