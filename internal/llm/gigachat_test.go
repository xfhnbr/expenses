package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xfhnbr/expenses/internal/models"
)

var testCategories = []*models.Category{
	{ID: 1, DisplayName: "Продукты", IsDefault: true},
	{ID: 2, DisplayName: "Транспорт", IsDefault: true},
}

func newTestServer(t *testing.T, chatHandler http.HandlerFunc) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "test-token"})
	})
	mux.HandleFunc("/chat", chatHandler)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func newClientWithServer(srv *httptest.Server) *GigaChat {
	return NewGigaChat("secret", srv.URL+"/oauth", srv.URL+"/chat")
}

func chatOK(content string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": content}},
			},
		})
	}
}

func TestClassifySuccess(t *testing.T) {
	var gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "test-token"})
	})
	mux.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		chatOK(`{"name":"яблоки","amount":100,"category_id":1}`)(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newClientWithServer(srv)
	name, amount, catID, err := client.Classify(context.Background(), "купил яблоки за 100 рублей", testCategories)

	assert.NoError(t, err)
	assert.Equal(t, "яблоки", name)
	assert.Equal(t, 100.0, amount)
	assert.Equal(t, int64(1), catID)
	assert.Equal(t, "Basic secret", gotAuth)
}

func TestClassifyEmptyCategories(t *testing.T) {
	client := NewGigaChat("secret", "http://unused", "http://unused")

	_, _, _, err := client.Classify(context.Background(), "text", nil)

	assert.Error(t, err)
}

func TestClassifyInvalidLLMJSON(t *testing.T) {
	srv := newTestServer(t, chatOK("не json"))
	client := newClientWithServer(srv)

	_, _, _, err := client.Classify(context.Background(), "text", testCategories)

	assert.Error(t, err)
}

func TestClassifyIncompleteData(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{"пустое имя", `{"name":"","amount":100,"category_id":1}`},
		{"нулевая сумма", `{"name":"яблоки","amount":0,"category_id":1}`},
		{"отрицательная сумма", `{"name":"яблоки","amount":-5,"category_id":1}`},
		{"нулевая категория", `{"name":"яблоки","amount":100,"category_id":0}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(t, chatOK(tc.content))
			client := newClientWithServer(srv)

			_, _, _, err := client.Classify(context.Background(), "text", testCategories)
			assert.Error(t, err)
		})
	}
}

func TestClassifyAuthServerError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newClientWithServer(srv)
	_, _, _, err := client.Classify(context.Background(), "text", testCategories)

	assert.Error(t, err)
}

func TestClassifyChatServerError(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	client := newClientWithServer(srv)

	_, _, _, err := client.Classify(context.Background(), "text", testCategories)

	assert.Error(t, err)
}
