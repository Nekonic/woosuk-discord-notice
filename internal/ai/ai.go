package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Processor handles the communication with Google Gemini API.
type Processor struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

// NewProcessor creates a new instance of Processor.
func NewProcessor(apiKey string) (*Processor, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	// Use the Gemini Pro model
	model := client.GenerativeModel("gemini-pro")

	return &Processor{
		client: client,
		model:  model,
	}, nil
}

// Summarize generates a 3-line summary and tags for the given content.
func (p *Processor) Summarize(ctx context.Context, content string) (string, []string, error) {
	prompt := fmt.Sprintf(`
다음 공지사항 내용을 3줄로 요약하고, 관련된 해시태그를 3개 추출해줘.
결과는 다음과 같은 형식으로 출력해줘:

요약:
1. 첫 번째 요약
2. 두 번째 요약
3. 세 번째 요약

태그: #태그1, #태그2, #태그3

---
공지사항 내용:
%s
`, content)

	resp, err := p.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", nil, err
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", nil, fmt.Errorf("no response from AI")
	}

	responseText := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
	
	// Simple parsing logic (can be improved)
	summary := ""
	var tags []string

	lines := strings.Split(responseText, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "요약:") {
			continue
		}
		if strings.HasPrefix(line, "태그:") {
			tagPart := strings.TrimPrefix(line, "태그:")
			tagParts := strings.Split(tagPart, ",")
			for _, t := range tagParts {
				tags = append(tags, strings.TrimSpace(t))
			}
			continue
		}
		if line != "" && !strings.HasPrefix(line, "---") {
			summary += line + "\n"
		}
	}

	return strings.TrimSpace(summary), tags, nil
}

// Close closes the Gemini client.
func (p *Processor) Close() {
	p.client.Close()
}
