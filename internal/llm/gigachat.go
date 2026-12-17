package llm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/xfhnbr/expenses/internal/models"
)

type GigaChat struct {
	clientSecret string
	authURL      string
	apiURL       string
	httpClient   *http.Client
}

func NewGigaChat(clientSecret, authURL, apiURL string) *GigaChat {
	return &GigaChat{
		clientSecret: clientSecret,
		authURL:      authURL,
		apiURL:       apiURL,
		httpClient: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

func (g *GigaChat) Classify(ctx context.Context, text string, categories []*models.Category) (string, float64, int64, error) {
	if len(categories) == 0 {
		return "", 0, 0, errors.New("список категорий пуст")
	}

	content, err := g.chat(ctx, buildPrompt(categories), text)
	if err != nil {
		return "", 0, 0, err
	}

	var resp struct {
		Name       string  `json:"name"`
		Amount     float64 `json:"amount"`
		CategoryID int64   `json:"category_id"`
	}
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		return "", 0, 0, fmt.Errorf("ошибка парсинга ответа LLM: %w", err)
	}
	if resp.Name == "" || resp.Amount <= 0 || resp.CategoryID <= 0 {
		return "", 0, 0, errors.New("LLM не смогла классифицировать")
	}
	return resp.Name, resp.Amount, resp.CategoryID, nil
}

func (g *GigaChat) chat(ctx context.Context, systemPrompt, userText string) (string, error) {
	token, err := g.getToken(ctx)
	if err != nil {
		return "", err
	}
	return g.doChat(ctx, token, systemPrompt, userText)
}

func (g *GigaChat) getToken(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.authURL, strings.NewReader("scope=GIGACHAT_API_PERS"))
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("RqUID", uuid.NewString())
	req.Header.Set("Authorization", "Basic "+g.clientSecret)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("получение ключа LLM: %d %s", resp.StatusCode, string(body))
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return "", err
	}
	if tokenResponse.AccessToken == "" {
		return "", errors.New("пустой токен")
	}
	return tokenResponse.AccessToken, nil
}

func (g *GigaChat) doChat(ctx context.Context, token, systemPrompt, userText string) (string, error) {
	body := map[string]any{
		"model": "GigaChat-2-Max",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userText},
		},
		"temperature": 0.3,
		"max_tokens":  256,
	}
	payload, _ := json.Marshal(body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.apiURL, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("чат с LLM: %d, %s", resp.StatusCode, string(body))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", err
	}
	if len(chatResp.Choices) == 0 {
		return "", errors.New("нет сообщений в ответе LLM")
	}
	return chatResp.Choices[0].Message.Content, nil
}

func buildPrompt(categories []*models.Category) string {
	var sb strings.Builder
	sb.WriteString("Ты — помощник по учёту финансов. Пользователь пишет о трате. ")
	sb.WriteString("Определи название траты, сумму и категорию из списка.\n")
	sb.WriteString("Категории:\n")
	for _, c := range categories {
		fmt.Fprintf(&sb, "%d. %s\n", c.ID, c.DisplayName)
	}
	sb.WriteString(`Ответь строго JSON без markdown и пояснений: {"name": "название", "amount": 100, "category_id": 1}. `)
	sb.WriteString(`Если не можешь определить — верни {"name": "", "amount": 0, "category_id": 0}.`)
	return sb.String()
}
