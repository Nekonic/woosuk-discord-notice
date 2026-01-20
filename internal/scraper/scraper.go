package scraper

import (
	"crypto/tls"
	"html"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"woosuk-discord-notice/internal/model"

	"github.com/gocolly/colly"
)

// Scraper handles the crawling logic for Woosuk University notices.
type Scraper struct {
	collector *colly.Collector
}

// NewScraper creates a new instance of Scraper.
func NewScraper() *Scraper {
	c := colly.NewCollector(
		// Remove AllowedDomains to avoid "Forbidden domain" issues with slight URL variations
		// colly.AllowedDomains("www.woosuk.ac.kr"),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"),
	)

	// Enable CookieJar to handle sessions
	jar, _ := cookiejar.New(nil)
	c.SetCookieJar(jar)

	// Custom Transport to handle TLS handshake issues
	c.WithTransport(&http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
			CipherSuites: []uint16{
				tls.TLS_RSA_WITH_AES_128_CBC_SHA,
				tls.TLS_RSA_WITH_AES_256_CBC_SHA,
				tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
				tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
			},
		},
	})

	// Set a reasonable delay
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*woosuk.ac.kr*",
		Parallelism: 2,
		RandomDelay: 2 * time.Second,
	})

	return &Scraper{
		collector: c,
	}
}

// GetNotices fetches the list of notices from the given URL.
func (s *Scraper) GetNotices(url string) ([]model.Notice, error) {
	var notices []model.Notice

	// Use the main collector to keep cookies
	c := s.collector

	// Strategy: Find the table that contains "제목" in its header (thead or first row)
	c.OnHTML("table", func(e *colly.HTMLElement) {
		// Check if this table has a header with "제목"
		hasTitleHeader := false
		e.ForEach("thead tr th", func(_ int, el *colly.HTMLElement) {
			if strings.Contains(el.Text, "제목") {
				hasTitleHeader = true
			}
		})
		// Sometimes headers are in td
		if !hasTitleHeader {
			e.ForEach("tr:first-child td", func(_ int, el *colly.HTMLElement) {
				if strings.Contains(el.Text, "제목") {
					hasTitleHeader = true
				}
			})
		}

		if hasTitleHeader {
			// Iterate over rows in tbody
			e.ForEach("tbody tr", func(_ int, row *colly.HTMLElement) {
				s.extractNoticeFromRow(row, &notices)
			})
		}
	})

	// c.OnError(func(r *colly.Response, err error) {
	// 	fmt.Println("Request URL:", r.Request.URL, "failed with response:", r, "\nError:", err)
	// })

	err := c.Visit(url)
	if err != nil {
		return nil, err
	}

	return notices, nil
}

func (s *Scraper) extractNoticeFromRow(row *colly.HTMLElement, notices *[]model.Notice) {
	var title, link, dateStr string

	// Try to find the link in any cell
	row.ForEach("td", func(i int, td *colly.HTMLElement) {
		anchor := td.ChildText("a")
		href := td.ChildAttr("a", "href")
		
		if anchor != "" && href != "" {
			title = strings.TrimSpace(anchor)
			link = href
		}

		text := strings.TrimSpace(td.Text)
		if len(text) == 10 && (strings.Contains(text, "-") || strings.Contains(text, ".")) {
			if _, err := time.Parse("2006-01-02", strings.ReplaceAll(text, ".", "-")); err == nil {
				dateStr = strings.ReplaceAll(text, ".", "-")
			}
		}
	})

	if title == "" || link == "" {
		return
	}

	// Unescape HTML entities in the link (e.g., &amp; -> &)
	link = html.UnescapeString(link)

	// Fix URL generation logic
	if !strings.HasPrefix(link, "http") {
		// Handle relative paths starting with ./ or /
		if strings.HasPrefix(link, "./") {
			link = link[1:] // Remove .
		}
		
		// If link starts with /, it's absolute path from root
		// But we need to check if it includes /main/
		if strings.HasPrefix(link, "/") {
			if !strings.HasPrefix(link, "/main/") {
				link = "/main" + link
			}
			link = "https://www.woosuk.ac.kr" + link
		} else if strings.HasPrefix(link, "?") {
			// If it starts with ?, append to /main/
			link = "https://www.woosuk.ac.kr/main/" + link
		} else {
			// Fallback
			link = "https://www.woosuk.ac.kr/main/" + link
		}
	}

	// Extract ID from URL (parameter 'no')
	id := ""
	u, err := url.Parse(link)
	if err == nil {
		id = u.Query().Get("no")
	}
	// Fallback ID if 'no' param is missing (use hash of link)
	if id == "" {
		// Simple fallback: use the last part of the path or just the link itself
		id = link
	}

	var createdAt time.Time
	if dateStr != "" {
		createdAt, _ = time.Parse("2006-01-02", dateStr)
	} else {
		createdAt = time.Now()
	}

	notice := model.Notice{
		ID:        id,
		Title:     title,
		Link:      link,
		CreatedAt: createdAt,
	}
	*notices = append(*notices, notice)
}

// GetNoticeContent fetches the content of a specific notice.
func (s *Scraper) GetNoticeContent(urlStr string) (string, error) {
	var content string
	// Use the same collector to share cookies
	c := s.collector

	// Set Referer header to trick the server (use the list page as referer)
	u, _ := url.Parse(urlStr)
	menuID := u.Query().Get("menu")
	referer := "https://www.woosuk.ac.kr/main/?menu=" + menuID
	
	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Referer", referer)
	})

	// Target .smartOutput directly as per the provided HTML
	c.OnHTML(".smartOutput", func(e *colly.HTMLElement) {
		var sb strings.Builder
		e.ForEach("p", func(_ int, p *colly.HTMLElement) {
			text := strings.TrimSpace(p.Text)
			if text != "" {
				sb.WriteString(text + "\n")
			}
		})
		content = sb.String()
		
		if len(content) < 10 {
			content = strings.TrimSpace(e.Text)
		}
	})

	// Fallback to .substance
	c.OnHTML(".substance", func(e *colly.HTMLElement) {
		if content == "" {
			content = strings.TrimSpace(e.Text)
		}
	})

	err := c.Visit(urlStr)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(content), nil
}
