package ui

import (
	"html/template"
	"strings"
)

// pageTemplateSource is the dashboard shell. It is an html/template rather than a
// concatenated string so the two injected values land in a parsed context instead
// of being spliced into markup: the bundled stylesheet in a CSS context and the
// build-info bootstrap in a script context. Splicing a JSON document between
// literal `<script>` … `</script>` tags is exactly the "unsafe quoting" pattern —
// a value carrying `</script>` (or a stray quote) closes the element early.
const pageTemplateSource = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>gavel · PR Dashboard</title>
    <link rel="icon" type="image/svg+xml" href="/favicon.svg">
    <link rel="apple-touch-icon" href="/brand/apple-touch-icon.png">
    <link rel="manifest" href="/manifest.webmanifest">
    <meta name="theme-color" content="#3578e5">
    <meta name="mobile-web-app-capable" content="yes">
    <meta name="apple-mobile-web-app-capable" content="yes">
    <meta name="apple-mobile-web-app-status-bar-style" content="default">
    <meta name="apple-mobile-web-app-title" content="gavel">
    <meta name="gavel-ui-build" content="{{.UIBuild}}">
    {{if .Inbox}}
    <script>
        // Apply Clicky's theme before first paint, without mounting ThemeProvider.
        (function () {
            var theme;
            try { theme = localStorage.getItem('clicky-ui-theme'); } catch (_) {}
            var dark = theme === 'dark' || (theme !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches);
            document.documentElement.dataset.theme = dark ? 'dark' : 'light';
        })();
    </script>
    <template id="dashboard-styles">{{end}}
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Open+Sans:wght@400;500;600;700&family=Fira+Code:wght@400;500;600&display=swap" rel="stylesheet">
    {{if .Inbox}}
    <link rel="stylesheet" href="/_assets/prui.css?v={{.UIBuild}}">
    </template>
    {{else}}
    <style>{{.BundleCSS}}</style>
    {{end}}
    <style>
        @keyframes gavel-progress-slide {
            0%   { left: -35%; }
            100% { left: 100%; }
        }
        .gavel-progress-bar {
            animation: gavel-progress-slide 1.1s ease-in-out infinite;
        }
    </style>
</head>
<body class="bg-background text-foreground">
    <div id="root"></div>
    <script>window.__GAVEL__={{.Build}}; window.__GAVEL_UI__={{.Frontend}};</script>
    {{if .Inbox}}
    <script type="module" src="/_assets/inbox.js?v={{.UIBuild}}"></script>
    {{else}}
    <script type="module" src="/_assets/prui.js"></script>
    {{end}}
</body>
</html>`

var pageTemplate = template.Must(template.New("page").Parse(pageTemplateSource))

// pageData binds the shell's dynamic values. BundleCSS is the embedded
// build artifact, marked as CSS so html/template emits it verbatim; Build is
// rendered by html/template's JS-context escaper, which serializes it as JSON
// and neutralizes any quote or `</script>` a build stamp might carry. UIBuild is
// the embedded bundle's id, compared by the page against the /api/events hello.
type pageData struct {
	Inbox     bool
	BundleCSS template.CSS
	Build     BuildInfo
	Frontend  BuildInfo
	UIBuild   string
}

// pageHTML renders the dashboard shell. The template is static and validated at
// init by template.Must, and BuildInfo is a struct of plain strings, so an
// execution failure can only be a programming error in this file — it panics
// rather than serving a truncated page, matching assetsHandler's treatment of a
// broken embed.
func pageHTML(data pageData) string {
	var buf strings.Builder
	if err := pageTemplate.Execute(&buf, data); err != nil {
		panic("ui: render dashboard page: " + err.Error())
	}
	return buf.String()
}
