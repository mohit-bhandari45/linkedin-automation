package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/mohit-bhandari45/linkedin-automation/internal/auth"
	"github.com/mohit-bhandari45/linkedin-automation/internal/browser"
	"github.com/mohit-bhandari45/linkedin-automation/internal/config"
	"github.com/mohit-bhandari45/linkedin-automation/internal/connection"
	"github.com/mohit-bhandari45/linkedin-automation/internal/logger"
	"github.com/mohit-bhandari45/linkedin-automation/internal/messaging"
	"github.com/mohit-bhandari45/linkedin-automation/internal/policy"
	"github.com/mohit-bhandari45/linkedin-automation/internal/search"
	"github.com/mohit-bhandari45/linkedin-automation/internal/state"
	"github.com/mohit-bhandari45/linkedin-automation/internal/stealth"
	"go.uber.org/zap"
)

func main() {
	// Load environment from .env (optional)
	_ = godotenv.Load()

	// ─────────────────────────────────────────────
	// 1. Load configuration
	// ─────────────────────────────────────────────
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	// ─────────────────────────────────────────────
	// 2. Initialize logger
	// ─────────────────────────────────────────────
	log, err := logger.New(cfg.App.Environment)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	log.Info("application starting",
		zap.String("env", cfg.App.Environment),
	)

	// ─────────────────────────────────────────────
	// 3. Initialize state store
	// ─────────────────────────────────────────────
	store, err := state.NewStore(cfg.State.DBPath)
	if err != nil {
		log.Fatal("failed to initialize state store", zap.Error(err))
	}
	defer store.Close()

	// ─────────────────────────────────────────────
	// 4. Activity scheduling (policy)
	// ─────────────────────────────────────────────
	if !policy.IsWithinBusinessHours(
		cfg.Schedule.StartHour,
		cfg.Schedule.EndHour,
	) {
		log.Warn("outside business hours, stopping execution")
		return
	}

	// ─────────────────────────────────────────────
	// 5. Check daily limits from state
	// ─────────────────────────────────────────────
	todayCount, err := store.GetConnectionRequestsCount(time.Now())
	if err != nil {
		log.Warn("failed to get daily count", zap.Error(err))
	} else if todayCount >= cfg.Limits.MaxConnectionsPerDay {
		log.Warn("daily connection limit reached",
			zap.Int("count", todayCount),
			zap.Int("limit", cfg.Limits.MaxConnectionsPerDay),
		)
		return
	}

	// ─────────────────────────────────────────────
	// 6. Rate limiting (policy)
	// ─────────────────────────────────────────────
	limiter := policy.NewRateLimiter(
		cfg.Limits.MaxConnectionsPerDay,
		time.Duration(cfg.Limits.CooldownSeconds)*time.Second,
	)

	// ─────────────────────────────────────────────
	// 7. Launch browser
	// ─────────────────────────────────────────────
	b, err := browser.Launch()
	if err != nil {
		log.Fatal("failed to launch browser", zap.Error(err))
	}
	defer b.MustClose()

	page := b.MustPage()

	// Setup fingerprint masking
	if err := browser.SetupFingerprintMasking(page); err != nil {
		log.Warn("failed to setup fingerprint masking", zap.Error(err))
	}

	// Set viewport
	page.MustSetViewport(
		cfg.Browser.ViewportWidth,
		cfg.Browser.ViewportHeight,
		1,
		false,
	)

	log.Info("browser launched and configured")

	// ─────────────────────────────────────────────
	// 8. Login
	// ─────────────────────────────────────────────
	log.Info("attempting login")
	stealth.HumanPause(1000, 2000)

	if err := auth.Login(page); err != nil {
		log.Fatal("login failed",
			zap.Error(err),
		)
	}

	log.Info("login successful")
	stealth.HumanPause(2000, 3000)

	// ─────────────────────────────────────────────
	// 9. Search for profiles
	// ─────────────────────────────────────────────
	log.Info("searching for profiles",
		zap.String("keywords", cfg.Search.Keywords),
		zap.String("job_title", cfg.Search.JobTitle),
		zap.String("company", cfg.Search.Company),
	)

	searchCriteria := search.Criteria{
		Keywords: cfg.Search.Keywords,
		JobTitle: cfg.Search.JobTitle,
		Company:  cfg.Search.Company,
		Location: cfg.Search.Location,
		MaxPages: cfg.Search.MaxPages,
	}

	profiles, err := search.FindProfiles(page, searchCriteria)
	if err != nil {
		log.Fatal("search failed", zap.Error(err))
	}

	log.Info("found profiles",
		zap.Int("count", len(profiles)),
	)

	if len(profiles) == 0 {
		log.Warn("no profiles found, exiting")
		return
	}

	// ─────────────────────────────────────────────
	// 10. Send connection requests
	// ─────────────────────────────────────────────
	connectionsSent := 0
	remainingLimit := cfg.Limits.MaxConnectionsPerDay - todayCount

	for _, profile := range profiles {
		if connectionsSent >= remainingLimit {
			log.Info("daily limit reached, stopping connection requests")
			break
		}

		// Check if already sent
		hasRequest, err := store.HasConnectionRequest(profile.URL)
		if err != nil {
			log.Warn("failed to check connection request",
				zap.String("profile", profile.URL),
				zap.Error(err),
			)
			continue
		}

		if hasRequest {
			log.Debug("connection request already sent",
				zap.String("profile", profile.URL),
			)
			continue
		}

		// Check rate limiter BEFORE attempting (but don't count yet)
		if err := limiter.Allow(); err != nil {
			log.Warn("rate limiter blocked, waiting...",
				zap.Error(err),
			)
			stealth.HumanPause(5000, 10000) // Wait longer
			continue
		}

		// Random hover before action
		if rand.Float64() < 0.3 {
			stealth.HoverRandomElement(page)
		}

		// Send connection request
		log.Info("sending connection request",
			zap.String("name", profile.Name),
			zap.String("url", profile.URL),
		)

		note := cfg.Connection.DefaultNote
		if note == "" {
			note = fmt.Sprintf("Hi %s! I'd love to connect.", profile.Name)
		}

		err = connection.SendConnectionRequest(page, profile.URL, note)
		if err != nil {
			if err == connection.ErrAlreadyConnected {
				log.Debug("already connected",
					zap.String("profile", profile.URL),
				)
				// Update status in store (don't count against limit)
				store.UpdateConnectionStatus(profile.URL, "accepted")
				// Don't increment rate limiter for already-connected
				continue
			} else {
				log.Warn("failed to send connection request",
					zap.String("profile", profile.URL),
					zap.Error(err),
				)
				// Don't increment rate limiter for failures
				continue
			}
		}

		// Only increment rate limiter AFTER successful connection request
		limiter.RecordAction()

		// Save to store
		err = store.AddConnectionRequest(profile.URL, profile.Name, note)
		if err != nil {
			log.Warn("failed to save connection request",
				zap.String("profile", profile.URL),
				zap.Error(err),
			)
		}

		connectionsSent++
		log.Info("connection request sent",
			zap.String("name", profile.Name),
			zap.Int("sent_today", connectionsSent),
		)

		// Human-like delay between requests
		stealth.HumanPause(3000, 6000)
		stealth.WanderMouse(page)
	}

	log.Info("connection requests completed",
		zap.Int("sent", connectionsSent),
	)

	// ─────────────────────────────────────────────
	// 11. Send follow-up messages (if enabled)
	// ─────────────────────────────────────────────
	if cfg.Messaging.Enabled {
		log.Info("checking for accepted connections to message")

		// Get accepted connections
		accepted, err := store.GetAcceptedConnections()
		if err != nil {
			log.Warn("failed to get accepted connections", zap.Error(err))
		} else {
			for _, conn := range accepted {
				// Check if already messaged
				hasMsg, err := store.HasMessage(conn.ProfileURL)
				if err != nil || hasMsg {
					continue
				}

				// Check if enough time has passed
				hoursSince := time.Since(conn.SentAt).Hours()
				if hoursSince < float64(cfg.Messaging.DelayHours) {
					continue
				}

				// Select random template
				template := ""
				if len(cfg.Messaging.Templates) > 0 {
					template = cfg.Messaging.Templates[rand.Intn(len(cfg.Messaging.Templates))]
				} else {
					template = "Hi {{name}}, thanks for connecting!"
				}

				// Replace template variables
				message := template
				message = strings.ReplaceAll(message, "{{name}}", conn.ProfileName)
				message = strings.ReplaceAll(message, "{{field}}", "your field")

				// Send message
				log.Info("sending follow-up message",
					zap.String("profile", conn.ProfileURL),
				)

				err = messaging.SendMessage(page, conn.ProfileURL, message)
				if err != nil {
					log.Warn("failed to send message",
						zap.String("profile", conn.ProfileURL),
						zap.Error(err),
					)
					continue
				}

				// Save message
				err = store.AddMessage(conn.ProfileURL, conn.ProfileName, message)
				if err != nil {
					log.Warn("failed to save message",
						zap.String("profile", conn.ProfileURL),
						zap.Error(err),
					)
				}

				stealth.HumanPause(5000, 10000)
			}
		}
	}

	log.Info("automation cycle completed")

	// Keep browser open for a bit to see results
	stealth.HumanPause(5000, 10000)
}
