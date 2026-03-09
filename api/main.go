package main

import (
	"fmt"
	"net/http"
)

const html = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Hello World</title>
  <style>
    body {
      margin: 0;
      display: flex;
      justify-content: center;
      align-items: center;
      min-height: 100vh;
      background: #0f172a;
      font-family: sans-serif;
    }
    h1 {
      font-size: 4rem;
      color: #f8fafc;
      letter-spacing: 0.05em;
    }
    span { color: #38bdf8; }
  </style>
</head>
<body>
  <h1>Hello, <span>World</span>!</h1>
</body>
</html>`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, html)
	})

	http.ListenAndServe(":8080", nil)
}
