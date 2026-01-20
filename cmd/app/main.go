package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"woosuk-discord-notice/internal/ai"
	"woosuk-discord-notice/internal/discord"
	"woosuk-discord-notice/internal/repository"
	"woosuk-discord-notice/internal/scraper"

	"github.com/robfig/cron/v3"
	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port int
	}
	Schedule struct {
		Cron string
	}
	Targets []struct {
		Name string
		URL  string
	}
	Discord struct {
		WebhookURL string `mapstructure:"webhook_url"`
	}
	Gemini struct {
		APIKey string `mapstructure:"api_key"`
	}
}

func main() {
	// 1. Load Configuration
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Unable to decode into struct: %v", err)
	}

	fmt.Println("Woosuk Discord Notice Service Started")
	fmt.Printf("Loaded %d targets\n", len(cfg.Targets))

	// 2. Initialize Components
	repo, err := repository.NewRepository("woosuk_notice.db")
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}

	scr := scraper.NewScraper()

	var aiProcessor *ai.Processor
	if cfg.Gemini.APIKey != "" {
		aiProcessor, err = ai.NewProcessor(cfg.Gemini.APIKey)
		if err != nil {
			log.Printf("Warning: Failed to initialize AI processor: %v", err)
		} else {
			defer aiProcessor.Close()
		}
	} else {
		log.Println("Warning: Gemini API Key is missing. AI summary will be skipped.")
	}

	var notifier *discord.Notifier
	if cfg.Discord.WebhookURL != "" {
		notifier = discord.NewNotifier(cfg.Discord.WebhookURL)
	} else {
		log.Println("Warning: Discord Webhook URL is missing. Notification will be skipped.")
	}

	// 3. Define Job
	job := func() {
		log.Println("Starting scheduled job...")
		run(cfg, scr, repo, aiProcessor, notifier)
		log.Println("Job finished.")
	}

	// 4. Run immediately once
	go job()

	// 5. Setup Cron
	c := cron.New()
	_, err = c.AddFunc(cfg.Schedule.Cron, job)
	if err != nil {
		log.Fatalf("Error adding cron job: %v", err)
	}
	c.Start()
	log.Printf("Cron scheduler started with schedule: %s", cfg.Schedule.Cron)

	// Keep running
	select {}
}

func run(cfg Config, scr *scraper.Scraper, repo *repository.Repository, aiProcessor *ai.Processor, notifier *discord.Notifier) {
	for _, target := range cfg.Targets {
		fmt.Printf("Checking target: %s (%s)\n", target.Name, target.URL)

		notices, err := scr.GetNotices(target.URL)
		if err != nil {
			log.Printf("Error scraping %s: %v", target.Name, err)
			continue
		}

		fmt.Printf("Found %d notices\n", len(notices))

		// Process notices in reverse order (oldest first) if needed, 
		// but usually we want latest. However, to notify in order, reverse might be better.
		// For now, let's just process as is (usually latest first).
		
		for i := range notices {
			notice := &notices[i]
			notice.Category = target.Name

			// Check if exists
			exists, err := repo.ExistsByURL(notice.Link)
			if err != nil {
				log.Printf("Error checking DB: %v", err)
				continue
			}

			if exists {
				continue
			}

			fmt.Printf("New notice found: %s\n", notice.Title)

			// Fetch Content
			content, err := scr.GetNoticeContent(notice.Link)
			if err != nil {
				log.Printf("Error fetching content for %s: %v", notice.Link, err)
				// Even if content fetch fails, we might want to save it to avoid infinite retries?
				// Or retry later? For now, let's skip saving so it retries.
				continue
			}
			notice.Content = content

			// AI Summary
			if aiProcessor != nil && notice.Content != "" {
				summary, tags, err := aiProcessor.Summarize(context.Background(), notice.Content)
				if err != nil {
					log.Printf("Error summarizing: %v", err)
					notice.Summary = "요약 실패: " + err.Error()
				} else {
					notice.Summary = summary
					notice.Tags = tags
				}
			} else {
				if notice.Content == "" {
					notice.Summary = "본문 내용을 가져오지 못했습니다."
				} else {
					notice.Summary = "AI 설정이 없어 요약하지 않음."
				}
			}

			// Send Notification
			if notifier != nil {
				err := notifier.SendNotice(notice)
				if err != nil {
					log.Printf("Error sending notification: %v", err)
					continue
				}
				fmt.Println("Notification sent!")
			} else {
				fmt.Println("Notification skipped (no webhook).")
			}

			// Save to DB
			if err := repo.SaveNotice(notice); err != nil {
				log.Printf("Error saving to DB: %v", err)
			} else {
				fmt.Println("Saved to DB.")
			}

			// Sleep to be polite
			time.Sleep(2 * time.Second)
		}
	}
}
