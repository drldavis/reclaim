package gotenberg

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderWithFooterSendsBothHTMLDocuments(t *testing.T) {
	var receivedFiles map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/forms/chromium/convert/html", r.URL.Path)
		receivedFiles = readMultipartFiles(t, r)
		w.Header().Set("Content-Type", "application/pdf")
		_, err := w.Write([]byte("%PDF-test"))
		require.NoError(t, err)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	pdf, err := client.RenderWithFooter(
		context.Background(), "<html>index</html>", "<html>footer</html>",
	)

	require.NoError(t, err)
	assert.Equal(t, []byte("%PDF-test"), pdf)
	assert.Equal(t, map[string]string{
		"index.html":  "<html>index</html>",
		"footer.html": "<html>footer</html>",
	}, receivedFiles)
}

func TestRenderStillSendsOnlyIndexHTML(t *testing.T) {
	var receivedFiles map[string]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedFiles = readMultipartFiles(t, r)
		_, err := w.Write([]byte("%PDF-test"))
		require.NoError(t, err)
	}))
	defer server.Close()

	pdf, err := NewClient(server.URL).Render(context.Background(), "<html>demo</html>")

	require.NoError(t, err)
	assert.Equal(t, []byte("%PDF-test"), pdf)
	assert.Equal(t, map[string]string{"index.html": "<html>demo</html>"}, receivedFiles)
}

func TestRenderWithFooterReturnsServerAndResponseErrors(t *testing.T) {
	t.Run("non-200 response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "render failed", http.StatusUnprocessableEntity)
		}))
		defer server.Close()

		_, err := NewClient(server.URL).RenderWithFooter(context.Background(), "index", "footer")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "gotenberg returned 422")
	})

	t.Run("truncated response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			_, err := w.Write([]byte("short"))
			require.NoError(t, err)
		}))
		defer server.Close()

		_, err := NewClient(server.URL).RenderWithFooter(context.Background(), "index", "footer")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "read gotenberg response")
	})
}

func readMultipartFiles(t *testing.T, r *http.Request) map[string]string {
	t.Helper()
	reader, err := r.MultipartReader()
	require.NoError(t, err)

	files := make(map[string]string)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		require.Equal(t, "files", part.FormName())
		content, err := io.ReadAll(part)
		require.NoError(t, err)
		files[part.FileName()] = string(content)
	}
	return files
}
