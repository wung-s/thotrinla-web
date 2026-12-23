package main

import (
	"bytes"
	_ "embed"
	"log"
	"log/slog"
	"net/http"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/wung-s/thotrinla-web/internal/obs"
)

//go:embed privacy-policy.md
var privacyPolicyMD []byte

var privacyPolicyHTML []byte

func init() {
	var body bytes.Buffer
	md := goldmark.New(goldmark.WithExtensions(extension.Table))
	if err := md.Convert(privacyPolicyMD, &body); err != nil {
		log.Fatalf("failed to render privacy policy markdown: %v", err)
	}

	var page bytes.Buffer
	page.WriteString(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Privacy Policy — Thotrin La</title>
<style>
:root { color-scheme: light dark; }
body { max-width: 760px; margin: 2rem auto; padding: 0 1rem; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif; line-height: 1.55; }
h1, h2, h3 { line-height: 1.25; }
h1 { font-size: 1.9rem; }
h2 { font-size: 1.4rem; margin-top: 2rem; }
h3 { font-size: 1.1rem; }
hr { border: none; border-top: 1px solid #ccc; margin: 2rem 0; }
table { border-collapse: collapse; width: 100%; margin: 1rem 0; font-size: 0.95rem; }
th, td { border: 1px solid #999; padding: 0.5rem 0.75rem; text-align: left; vertical-align: top; }
th { background: rgba(0,0,0,0.04); }
code { background: rgba(0,0,0,0.06); padding: 0.1rem 0.3rem; border-radius: 3px; font-size: 0.9em; }
@media (prefers-color-scheme: dark) {
  th { background: rgba(255,255,255,0.08); }
  code { background: rgba(255,255,255,0.1); }
  hr { border-top-color: #555; }
  th, td { border-color: #555; }
}
</style>
</head>
<body>
`)
	page.Write(body.Bytes())
	page.WriteString("</body>\n</html>\n")
	privacyPolicyHTML = page.Bytes()
}

func privacyPolicy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write(privacyPolicyHTML); err != nil {
		slog.ErrorContext(r.Context(), "write privacy policy", obs.ErrorField(err))
	}
}
