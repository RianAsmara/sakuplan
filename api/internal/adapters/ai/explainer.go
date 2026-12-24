// Package ai adapts an OpenAI-compatible chat completions API.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/sakuplan/api/internal/ports"
)

const (
	callTimeout      = 5 * time.Second
	maxResponseBytes = 64 << 10
	maxOutputTokens  = 200

	systemPrompt = "Kamu menjelaskan saran anggaran bulanan kepada pengguna aplikasi keuangan pribadi. " +
		"Tulis satu atau dua kalimat bahasa Indonesia yang ramah, sebagai pertimbangan dan bukan perintah atau penilaian, paling banyak 250 karakter, teks polos tanpa markdown. " +
		"Gunakan hanya kategori dan nominal yang diberikan. Tulis nominal dengan angka, misalnya Rp1.500.000. Jangan menghitung atau menambahkan angka atau persentase lain, dan jangan memberi nasihat investasi. " +
		"Arti reason_code: SPENDING_ABOVE_ALLOCATION berarti rata-rata pengeluaran di atas alokasi, " +
		"SPENDING_WITHOUT_ALLOCATION berarti belum ada alokasi, SPENDING_BELOW_ALLOCATION berarti rata-rata jauh di bawah alokasi."
)

type Config struct {
	BaseURL string
	APIKey  string
	Model   string
}

type Explainer struct {
	config Config
	client *http.Client
	logger *slog.Logger
}

func NewExplainer(config Config, logger *slog.Logger) *Explainer {
	config.BaseURL = strings.TrimRight(config.BaseURL, "/")
	return &Explainer{config: config, logger: logger, client: &http.Client{
		Timeout: callTimeout,
		// A redirect would resend the request body to a host nobody configured.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type completionRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
}

type completionResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

type facts struct {
	ReasonCode string `json:"reason_code"`
	Category   string `json:"kategori"`
	Average    int64  `json:"rata_rata_pengeluaran_per_bulan_rupiah"`
	Current    int64  `json:"alokasi_sekarang_rupiah"`
	Suggested  int64  `json:"alokasi_disarankan_rupiah"`
}

// Explain returns the provider's text as is. Failures are logged by class only:
// neither the request, the response, nor the key appears in logs or errors.
func (e *Explainer) Explain(ctx context.Context, in ports.SuggestionFacts) (string, error) {
	started := time.Now()
	text, err := e.complete(ctx, in)
	outcome := "ok"
	if err != nil {
		outcome = err.Error()
	}
	e.logger.Info("ai_explanation", "outcome", outcome, "duration_ms", time.Since(started).Milliseconds())
	return text, err
}

func (e *Explainer) complete(ctx context.Context, in ports.SuggestionFacts) (string, error) {
	content, err := json.Marshal(facts{ReasonCode: string(in.ReasonCode), Category: in.CategoryName, Average: in.AverageAmount.Int64(), Current: in.CurrentAmount.Int64(), Suggested: in.SuggestedAmount.Int64()})
	if err != nil {
		return "", errors.New("encode_request")
	}
	body, err := json.Marshal(completionRequest{Model: e.config.Model, MaxTokens: maxOutputTokens, Messages: []message{{Role: "system", Content: systemPrompt}, {Role: "user", Content: string(content)}}})
	if err != nil {
		return "", errors.New("encode_request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.config.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", errors.New("build_request")
	}
	req.Header.Set("Authorization", "Bearer "+e.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		return "", errors.New(failureClass(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status_%d", resp.StatusCode)
	}
	var out completionResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&out); err != nil {
		if ctx.Err() != nil {
			return "", errors.New("timeout")
		}
		return "", errors.New("decode_response")
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return "", errors.New("empty_response")
	}
	return out.Choices[0].Message.Content, nil
}

func failureClass(err error) string {
	var timeout interface{ Timeout() bool }
	if errors.Is(err, context.Canceled) || (errors.As(err, &timeout) && timeout.Timeout()) {
		return "timeout"
	}
	return "network"
}
