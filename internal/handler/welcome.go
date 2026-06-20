package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

const welcomeHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Reclaim</title>
  <style>
    body {
      margin: 0;
      display: flex;
      align-items: center;
      justify-content: center;
      min-height: 100vh;
      background: #0F172A;
      color: #F8FAFC;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      text-align: center;
      padding: 24px;
    }
    h1 { font-size: 1.5rem; margin-bottom: 8px; }
    p { color: #94A3B8; }
  </style>
</head>
<body>
  <div>
    <h1>You're all set</h1>
    <p>Return to the Reclaim app to sign in.</p>
  </div>
</body>
</html>`

// Welcome handles GET /welcome. No auth required.
// It exists as the redirect target for Clerk's hosted invite/sign-up flow,
// since the app has no companion website.
func Welcome(c echo.Context) error {
	return c.HTML(http.StatusOK, welcomeHTML)
}
