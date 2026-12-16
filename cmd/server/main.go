package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/dnd-campaign/manager/internal/api"
	"github.com/dnd-campaign/manager/internal/api/handlers"
	"github.com/dnd-campaign/manager/internal/api/middleware"
	"github.com/dnd-campaign/manager/internal/application/encounter"
	"github.com/dnd-campaign/manager/internal/application/memory"
	"github.com/dnd-campaign/manager/internal/application/story"
	"github.com/dnd-campaign/manager/internal/application/turn"
	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
	"github.com/dnd-campaign/manager/internal/infrastructure/config"
	"github.com/dnd-campaign/manager/internal/infrastructure/database/mongodb"
	"github.com/rs/zerolog"
)

func main() {
	// Initialize logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	logger.Info().Msg("Starting D&D Campaign Manager...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	token := os.Getenv("DND_API_TOKEN")
	if len(token) < 32 || strings.ContainsAny(token, " \t\r\n") {
		logger.Fatal().Msg("Set DND_API_TOKEN to a random secret of at least 32 characters without whitespace")
	}
	// Initialize MongoDB client
	mongoClient, err := mongodb.NewClient(mongodb.Config{
		URI:            cfg.MongoDB.URI,
		Database:       cfg.MongoDB.Database,
		Username:       cfg.MongoDB.Username,
		Password:       cfg.MongoDB.Password,
		AuthSource:     cfg.MongoDB.AuthSource,
		MaxPoolSize:    cfg.MongoDB.MaxPoolSize,
		MinPoolSize:    cfg.MongoDB.MinPoolSize,
		ConnectTimeout: cfg.MongoDB.ConnectTimeout,
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Close(ctx); err != nil {
			logger.Error().Err(err).Msg("Error closing MongoDB connection")
		}
	}()

	logger.Info().Msg("Connected to MongoDB")

	// Initialize collections and indexes
	ctx := context.Background()
	if err := mongoClient.InitializeCollections(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Failed to initialize collections")
	}
	if err := mongoClient.CreateIndexes(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Failed to create indexes")
	}

	// Initialize repositories
	campaignRepo := mongodb.NewCampaignRepository(mongoClient)
	characterRepo := mongodb.NewCharacterRepository(mongoClient)
	monsterRepo := mongodb.NewMonsterRepository(mongoClient)
	npcRepo := mongodb.NewNPCRepository(mongoClient)
	storyRepo := mongodb.NewStoryRepository(mongoClient)
	sessionRepo := mongodb.NewSessionRepository(mongoClient)
	locationRepo := mongodb.NewLocationRepository(mongoClient, sessionRepo)
	// The event repository writes through the session repository so a logged
	// roll or AI call also lands in the session's running totals.
	eventRepo := mongodb.NewStoryEventRepository(mongoClient, sessionRepo)
	encounterRepo := mongodb.NewEncounterRepository(mongoClient)

	// One roller for the process: seeded from the OS, shared by everything
	// that needs randomness.
	roller := dice.New()

	// The AI service and rules engine behind the turn endpoint. A missing key
	// is fatal here rather than a surprise on the first player action.
	aiService, err := ai.NewService(ai.ClientConfig{
		Provider:        cfg.AI.Provider,
		APIKey:          cfg.AI.APIKey,
		BaseURL:         cfg.AI.BaseURL,
		Model:           cfg.AI.Model,
		Timeout:         cfg.AI.Timeout,
		MaxRetries:      cfg.AI.MaxRetries,
		RequestsPerHour: cfg.RateLimit.AIRequestsPerHour,
		Pricing: ai.Pricing{
			PromptUSDPerMillion:     cfg.AI.Pricing.PromptUSDPerMillion,
			CompletionUSDPerMillion: cfg.AI.Pricing.CompletionUSDPerMillion,
		},
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to create the AI service")
	}
	defer aiService.Close()

	// Reuse of scene descriptions, off unless configured. Only an identical
	// prompt hits, so a party walking back into a described room is free while
	// anything that changed is not.
	if cfg.Memory.CacheSize > 0 {
		aiService.EnableCache(cfg.Memory.CacheSize, cfg.Memory.CacheTTL)
		logger.Info().
			Int("entries", cfg.Memory.CacheSize).
			Dur("ttl", cfg.Memory.CacheTTL).
			Msg("Scene description caching enabled")
	}

	turnService := turn.NewService(
		characterRepo, monsterRepo, sessionRepo, eventRepo,
		aiService, rules.NewEngine(roller),
	)

	// The campaign's memory. NewService already gave the turn a budgeted view
	// of recent events; this replaces it with one that also carries the rolling
	// summary, so a campaign does not forget its first session once the log
	// outgrows a context window.
	// Monster turns. The tracker knew whose turn it was and the engine knew how
	// to resolve an attack; this is the thread between them.
	encounterTurns := encounter.NewService(
		encounterRepo, monsterRepo, characterRepo, eventRepo,
		aiService, rules.NewEngine(roller),
	)

	campaignMemory := memory.New(eventRepo, campaignRepo, aiService)
	campaignMemory.Story = storyRepo
	turnService.NPCs = npcRepo
	turnService.Places = locationRepo

	// The fight a player's turn happens inside: whose turn it is, what they
	// have left to spend, and the combatant a spell's condition lands on.
	turnService.Encounters = encounterRepo
	campaignMemory.Budget = memory.Budget{
		MaxTokens: cfg.Memory.MaxTokens,
		MinRecent: cfg.Memory.MinRecent,
	}
	campaignMemory.Window = cfg.Memory.Window
	campaignMemory.CompactAfter = cfg.Memory.CompactAfter
	campaignMemory.Retain = cfg.Memory.Retain
	turnService.Memory = campaignMemory
	turnService.Compactor = campaignMemory

	// Initialize handlers. Each needs the other's repository: campaigns cascade
	// their characters on delete, characters resolve their campaign by _id.
	campaignHandler := handlers.NewCampaignHandler(
		campaignRepo, characterRepo, monsterRepo, npcRepo, storyRepo, locationRepo, sessionRepo, eventRepo, encounterRepo)
	characterHandler := handlers.NewCharacterHandler(characterRepo, campaignRepo, roller)
	monsterHandler := handlers.NewMonsterHandler(monsterRepo, campaignRepo)
	sessionHandler := handlers.NewSessionHandler(sessionRepo, eventRepo, campaignRepo)
	actionHandler := handlers.NewActionHandler(turnService, campaignRepo)
	combatHandler := handlers.NewCombatHandler(
		encounterRepo, characterRepo, monsterRepo, sessionRepo, campaignRepo, roller, encounterTurns)
	diceHandler := handlers.NewDiceHandler(roller)
	npcHandler := handlers.NewNPCHandler(npcRepo, campaignRepo, aiService)
	storyReview := story.NewService(storyRepo, eventRepo, aiService)
	storyHandler := handlers.NewStoryHandler(storyRepo, campaignRepo, storyReview)
	locationHandler := handlers.NewLocationHandler(locationRepo, campaignRepo)

	// Create API server
	server := api.NewServer(api.ServerConfig{
		OperatorToken: token,
		Host:          cfg.App.Host,
		Port:          cfg.App.Port,
		Debug:         cfg.App.Debug,
		ReadTimeout:   15 * time.Second,
		WriteTimeout:  90 * time.Second,
		IdleTimeout:   60 * time.Second,
		Logger:        logger,
		CORS: middleware.CORSConfig{
			AllowedOrigins:   cfg.CORS.AllowedOrigins,
			AllowCredentials: cfg.CORS.AllowCredentials,
		},
		RateLimit: middleware.RateLimitConfig{
			RequestsPerMinute: cfg.RateLimit.RequestsPerMinute,
			Burst:             cfg.RateLimit.Burst,
		},
	}, campaignHandler, characterHandler, monsterHandler, sessionHandler, actionHandler, combatHandler,
		diceHandler, npcHandler, storyHandler, locationHandler)

	// Start server in goroutine
	go func() {
		logger.Info().Str("host", cfg.App.Host).Int("port", cfg.App.Port).Msg("Starting HTTP server")
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
}
