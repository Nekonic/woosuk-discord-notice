package discord

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"woosuk-discord-notice/internal/model"
)

// Notifier handles sending messages to Discord via Webhook.
type Notifier struct {
	WebhookURL string
}

// NewNotifier creates a new instance of Notifier.
func NewNotifier(webhookURL string) *Notifier {
	return &Notifier{
		WebhookURL: webhookURL,
	}
}

// DiscordEmbed represents the structure of a Discord Embed message.
type DiscordEmbed struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	URL         string       `json:"url"`
	Color       int          `json:"color"`
	Fields      []EmbedField `json:"fields,omitempty"`
	Footer      *EmbedFooter `json:"footer,omitempty"`
	Timestamp   string       `json:"timestamp,omitempty"`
}

// EmbedField represents a field in a Discord Embed.
type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// EmbedFooter represents the footer of a Discord Embed.
type EmbedFooter struct {
	Text string `json:"text"`
}

// WebhookPayload represents the payload sent to the Discord Webhook.
type WebhookPayload struct {
	Embeds []DiscordEmbed `json:"embeds"`
}

// SendNotice sends a notice to Discord.
func (n *Notifier) SendNotice(notice *model.Notice) error {
	if n.WebhookURL == "" {
		return fmt.Errorf("webhook URL is empty")
	}

	// Create tags string
	tagsStr := strings.Join(notice.Tags, " ")

	embed := DiscordEmbed{
		Title:       notice.Title,
		Description: notice.Summary,
		URL:         notice.Link,
		Color:       0x00ff00, // Green color
		Fields: []EmbedField{
			{
				Name:   "태그",
				Value:  tagsStr,
				Inline: false,
			},
			{
				Name:   "게시판",
				Value:  notice.Category,
				Inline: true,
			},
		},
		Footer: &EmbedFooter{
			Text: "Woosuk University Notice Bot",
		},
		Timestamp: notice.CreatedAt.Format(time.RFC3339),
	}

	payload := WebhookPayload{
		Embeds: []DiscordEmbed{embed},
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(n.WebhookURL, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send webhook, status code: %d", resp.StatusCode)
	}

	return nil
}
