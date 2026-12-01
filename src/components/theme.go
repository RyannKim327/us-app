package src_components

import (
	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/elements"
)

const sunIcon = `<svg class="theme-toggle__icon theme-toggle__icon--sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
  <circle cx="12" cy="12" r="4"/>
  <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>
</svg>`

const moonIcon = `<svg class="theme-toggle__icon theme-toggle__icon--moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
  <path d="M21 12.8A8.5 8.5 0 1 1 11.2 3a6.6 6.6 0 0 0 9.8 9.8Z"/>
</svg>`

const themeScript = `<script>
(function () {
  var root = document.documentElement;
  try {
    var saved = localStorage.getItem("us-app-theme");
    if (saved === "light" || saved === "dark") {
      root.setAttribute("data-theme", saved);
    }
  } catch (error) {}
  document.addEventListener("click", function (event) {
    var trigger = event.target.closest("[data-theme-toggle]");
    if (!trigger) return;
    var current = root.getAttribute("data-theme");
    if (current !== "light" && current !== "dark") {
      current = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    }
    var next = current === "dark" ? "light" : "dark";
    root.setAttribute("data-theme", next);
    try {
      localStorage.setItem("us-app-theme", next);
    } catch (error) {}
  });
})();
</script>`

func ThemeToggle() string {
	return elements.Button(constellation.WebComponent{
		Class: "theme-toggle",
		Attributes: map[string]string{
			"type":              "button",
			"data-theme-toggle": "",
			"aria-label":        "Toggle dark mode",
			"title":             "Toggle dark mode",
		},
		Children: []any{sunIcon, moonIcon},
	})
}

func ThemeScript() string {
	return themeScript
}
