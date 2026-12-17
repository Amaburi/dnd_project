package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/dnd-campaign/manager/internal/api/handlers"
	"github.com/dnd-campaign/manager/internal/api/middleware"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// ServerConfig holds server configuration
type ServerConfig struct {
	OperatorToken string
	Host          string
	Port          int
	Debug         bool
	ReadTimeout   time.Duration
	WriteTimeout  time.Duration
	IdleTimeout   time.Duration

	// Logger receives one structured line per request. The zero value is a
	// silent logger, which is what tests want.
	Logger zerolog.Logger

	CORS      middleware.CORSConfig
	RateLimit middleware.RateLimitConfig
}

// Server wraps the HTTP server
type Server struct {
	router           *gin.Engine
	server           *http.Server
	config           ServerConfig
	campaignHandler  *handlers.CampaignHandler
	characterHandler *handlers.CharacterHandler
	monsterHandler   *handlers.MonsterHandler
	sessionHandler   *handlers.SessionHandler
	actionHandler    *handlers.ActionHandler
	combatHandler    *handlers.CombatHandler
	diceHandler      *handlers.DiceHandler
	npcHandler       *handlers.NPCHandler
	storyHandler     *handlers.StoryHandler
	locationHandler  *handlers.LocationHandler
}

// NewServer creates a new API server
func NewServer(
	cfg ServerConfig,
	campaignHandler *handlers.CampaignHandler,
	characterHandler *handlers.CharacterHandler,
	monsterHandler *handlers.MonsterHandler,
	sessionHandler *handlers.SessionHandler,
	actionHandler *handlers.ActionHandler,
	combatHandler *handlers.CombatHandler,
	diceHandler *handlers.DiceHandler,
	npcHandler *handlers.NPCHandler,
	storyHandler *handlers.StoryHandler,
	locationHandler *handlers.LocationHandler,
) *Server {
	// Honour the configured environment instead of pinning release mode, so
	// app.debug actually changes anything.
	if cfg.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	_ = router.SetTrustedProxies(nil)

	srv := &Server{
		router: router,
		server: &http.Server{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Handler:      router,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
		config:           cfg,
		campaignHandler:  campaignHandler,
		characterHandler: characterHandler,
		monsterHandler:   monsterHandler,
		sessionHandler:   sessionHandler,
		actionHandler:    actionHandler,
		combatHandler:    combatHandler,
		diceHandler:      diceHandler,
		npcHandler:       npcHandler,
		storyHandler:     storyHandler,
		locationHandler:  locationHandler,
	}

	srv.setupMiddleware()
	srv.setupRoutes()

	return srv
}

// setupMiddleware configures middleware.
//
// Order matters and is deliberate: the request id comes first so everything
// after it can log one, recovery wraps the handlers so a panic is still
// answered in JSON, and CORS sits ahead of the rate limiter so a browser
// preflight is answered rather than counted against the budget.
func (s *Server) setupMiddleware() {
	s.router.Use(
		middleware.RequestID(),
		middleware.Logger(s.config.Logger),
		middleware.Recovery(s.config.Logger),
		middleware.ErrorHandler(s.config.Logger),
		middleware.CORS(s.config.CORS),
		middleware.RateLimit(s.config.RateLimit),
	)
}

// setupRoutes configures API routes
func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"time":   time.Now().UTC(),
		})
	})

	// API v1 routes
	v1 := s.router.Group("/api/v1", middleware.Operator(s.config.OperatorToken), middleware.CampaignWriter())
	{
		// Campaign routes
		v1.POST("/campaigns", s.campaignHandler.CreateCampaign)
		v1.GET("/campaigns", s.campaignHandler.ListCampaigns)
		v1.GET("/campaigns/:id", s.campaignHandler.GetCampaign)
		v1.GET("/campaigns/:id/world", s.campaignHandler.World)
		v1.PUT("/campaigns/:id", s.campaignHandler.UpdateCampaign)
		v1.DELETE("/campaigns/:id", s.campaignHandler.DeleteCampaign)

		// Character routes
		v1.POST("/campaigns/:id/characters", s.characterHandler.CreateCharacter)
		v1.POST("/campaigns/:id/heroes", s.characterHandler.LinkHero)
		v1.GET("/campaigns/:id/characters", s.characterHandler.ListCharacters)
		v1.GET("/campaigns/:id/characters/:char_id", s.characterHandler.GetCharacter)
		v1.PUT("/campaigns/:id/characters/:char_id", s.characterHandler.UpdateCharacter)
		v1.DELETE("/campaigns/:id/characters/:char_id", s.characterHandler.DeleteCharacter)

		// Resting is what makes spell slots and hit points a renewable
		// resource rather than a countdown to the end of the campaign.
		v1.POST("/campaigns/:id/characters/:char_id/rest", s.characterHandler.Rest)
		v1.POST("/campaigns/:id/characters/:char_id/level-up", s.characterHandler.LevelUp)

		// Monster statblock routes
		v1.POST("/campaigns/:id/monsters", s.monsterHandler.CreateMonster)
		v1.GET("/campaigns/:id/monsters", s.monsterHandler.ListMonsters)
		v1.POST("/campaigns/:id/monsters/seed", s.monsterHandler.SeedMonsters)
		v1.GET("/campaigns/:id/monsters/:monster_id", s.monsterHandler.GetMonster)
		v1.PUT("/campaigns/:id/monsters/:monster_id", s.monsterHandler.UpdateMonster)
		v1.DELETE("/campaigns/:id/monsters/:monster_id", s.monsterHandler.DeleteMonster)

		// Session routes. "active" is registered before ":session_id" is
		// reached by any request that could match both.
		v1.POST("/campaigns/:id/sessions", s.sessionHandler.CreateSession)
		v1.GET("/campaigns/:id/sessions", s.sessionHandler.ListSessions)
		v1.GET("/campaigns/:id/sessions/active", s.sessionHandler.GetActiveSession)
		v1.GET("/campaigns/:id/sessions/:session_id", s.sessionHandler.GetSession)
		v1.PUT("/campaigns/:id/sessions/:session_id", s.sessionHandler.UpdateSession)
		v1.DELETE("/campaigns/:id/sessions/:session_id", s.sessionHandler.DeleteSession)
		v1.POST("/campaigns/:id/sessions/:session_id/start", s.sessionHandler.StartSession)
		v1.POST("/campaigns/:id/sessions/:session_id/end", s.sessionHandler.EndSession)

		// Story events: the append-only log of what happened.
		v1.POST("/campaigns/:id/sessions/:session_id/events", s.sessionHandler.AppendEvent)
		v1.GET("/campaigns/:id/sessions/:session_id/events", s.sessionHandler.ListEvents)
		v1.GET("/campaigns/:id/events/recent", s.sessionHandler.RecentEvents)

		// One player action, end to end: parse, resolve, persist, narrate, log.
		v1.POST("/campaigns/:id/actions/status", s.actionHandler.Status)
		v1.POST("/campaigns/:id/actions", s.actionHandler.TakeAction)

		// Combat encounters: initiative, turn order and the fight's own log.
		v1.POST("/campaigns/:id/encounters", s.combatHandler.CreateEncounter)
		v1.GET("/campaigns/:id/encounters", s.combatHandler.ListEncounters)
		v1.GET("/campaigns/:id/encounters/active", s.combatHandler.GetActiveEncounter)
		v1.GET("/campaigns/:id/encounters/:encounter_id", s.combatHandler.GetEncounter)
		v1.DELETE("/campaigns/:id/encounters/:encounter_id", s.combatHandler.DeleteEncounter)
		v1.GET("/campaigns/:id/encounters/:encounter_id/stats", s.combatHandler.EncounterStats)
		v1.POST("/campaigns/:id/encounters/:encounter_id/combatants", s.combatHandler.AddCombatant)
		v1.POST("/campaigns/:id/encounters/:encounter_id/initiative", s.combatHandler.RollInitiative)
		v1.POST("/campaigns/:id/encounters/:encounter_id/next-turn", s.combatHandler.NextTurn)

		// The half of combat that was missing: actually playing a monster's
		// turn, rather than only tracking whose turn it is.
		v1.POST("/campaigns/:id/encounters/:encounter_id/resolve-turn", s.combatHandler.ResolveTurn)

		// A declared reaction. Players take theirs here; so does a monster when
		// the DM rules that something ran past it.
		v1.POST("/campaigns/:id/encounters/:encounter_id/opportunity-attack", s.combatHandler.OpportunityAttack)
		v1.POST("/campaigns/:id/encounters/:encounter_id/end", s.combatHandler.EndEncounter)

		// NPCs. The people the party meets, and who remember them.
		v1.POST("/campaigns/:id/npcs", s.npcHandler.CreateNPC)
		v1.POST("/campaigns/:id/npcs/presets", s.npcHandler.InstallCast)
		v1.GET("/campaigns/:id/npcs", s.npcHandler.ListNPCs)
		v1.GET("/campaigns/:id/npcs/:npc_id", s.npcHandler.GetNPC)
		v1.PUT("/campaigns/:id/npcs/:npc_id", s.npcHandler.UpdateNPC)
		v1.DELETE("/campaigns/:id/npcs/:npc_id", s.npcHandler.DeleteNPC)

		// Fill in who someone is, without touching what they have earned.
		v1.POST("/campaigns/:id/npcs/:npc_id/describe", s.npcHandler.Describe)

		// Plot threads and consequences: the DM's outstanding work, which is
		// what it otherwise forgets between sessions.
		v1.POST("/campaigns/:id/threads", s.storyHandler.CreateThread)
		v1.GET("/campaigns/:id/threads", s.storyHandler.ListThreads)
		v1.GET("/campaigns/:id/threads/:thread_id", s.storyHandler.GetThread)
		v1.POST("/campaigns/:id/threads/:thread_id/advance", s.storyHandler.AdvanceThread)
		v1.POST("/campaigns/:id/threads/:thread_id/resolve", s.storyHandler.ResolveThread)

		v1.POST("/campaigns/:id/consequences", s.storyHandler.CreateConsequence)
		v1.GET("/campaigns/:id/consequences", s.storyHandler.ListConsequences)
		v1.POST("/campaigns/:id/consequences/:consequence_id/settle", s.storyHandler.SettleConsequence)

		// Places, and the things in them a player can act on.
		v1.POST("/campaigns/:id/locations", s.locationHandler.CreateLocation)
		v1.GET("/campaigns/:id/locations", s.locationHandler.ListLocations)
		v1.GET("/campaigns/:id/locations/:location_id", s.locationHandler.GetLocation)
		v1.PUT("/campaigns/:id/locations/:location_id", s.locationHandler.UpdateLocation)

		// What the party can see right now -- the same block the DM is given,
		// so a UI shows exactly what the model was told and nothing more.
		v1.GET("/campaigns/:id/scene", s.locationHandler.CurrentScene)

		// Story arcs: where the campaign is, which is what tells the DM whether
		// to build tension or land it.
		v1.POST("/campaigns/:id/arcs", s.storyHandler.CreateArc)
		v1.GET("/campaigns/:id/arcs", s.storyHandler.ListArcs)
		v1.GET("/campaigns/:id/arcs/:arc_id", s.storyHandler.GetArc)
		v1.POST("/campaigns/:id/arcs/:arc_id/advance", s.storyHandler.AdvanceArc)
		v1.POST("/campaigns/:id/arcs/:arc_id/complete", s.storyHandler.CompleteArc)

		// One pass over recent play that writes down what it opened. Run at a
		// session boundary, not per turn.
		v1.POST("/campaigns/:id/story/review", s.storyHandler.Review)

		// Dice. Not campaign-scoped: a roll is not campaign state, and making
		// the client name a campaign to roll a d20 would be ceremony for
		// nothing. The probability routes roll nothing at all.
		v1.POST("/dice/roll", s.diceHandler.Roll)
		v1.POST("/dice/d20", s.diceHandler.RollD20)
		v1.POST("/dice/damage", s.diceHandler.RollDamage)
		v1.GET("/dice/probability", s.diceHandler.Probability)
		v1.POST("/dice/probability/check", s.diceHandler.CheckProbability)
		v1.POST("/dice/probability/attack", s.diceHandler.AttackProbability)
	}
}

// Start begins serving requests
func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
