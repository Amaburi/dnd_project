# AI D&D Campaign Manager

Ashwoven 1.1.1 includes the [single-player web client and local setup guide](web/README.md#sesi-ai-di-komputer-sendiri). Use this branch for both services. The Go server binds to loopback by default.
The [world ledger](web/README.md#jejak-dunia-11) tracks delayed consequences across sessions.
See the [harbor council](web/README.md#dewan-pelabuhan) and [optional live provider check](web/README.md#uji-provider-dari-macos).


An AI-powered Dungeons & Dragons campaign management system built with Go, MongoDB, and any
OpenAI-compatible AI provider (Groq by default).

## Features

- 🎲 **Dice Rolling System**: Full D&D 5e dice mechanics with advantage/disadvantage
- 🤖 **AI Dungeon Master**: Dynamic narrative generation, provider-agnostic (Groq, DeepSeek, OpenAI, local)
- ⚔️ **Combat System**: Initiative tracking, turns, and combat resolution
- 👥 **Character Management**: Full character sheet support
- 📖 **Story Tracking**: Campaign narrative and session history
- 💾 **MongoDB Storage**: Persistent campaign data
- 🕯️ **A world to touch**: rooms with searchable, lockable, hidden things — and lighting that matters
- 💸 **Scene caching**: walk back into a described room for free
- 📖 **Story arcs**: the DM knows which act it is in, and an arc cannot end with threads dangling
- 🧵 **Plot threads & consequences**: the DM stops dropping storylines it opened
- 🧑 **NPCs remember you**: attitude, memory of what you did, and dialogue that reflects both
- ⚔️ **A real action economy**: turn order enforced; Extra Attack, Cunning Action, Action Surge,
  the bonus action spell rule, two-weapon fighting, Sneak Attack, grapple and shove, cover,
  opportunity attacks, surprise — and monsters that multiattack and bosses that resist
- 🩸 **Monsters fight back**: `POST /encounters/:id/resolve-turn` plays a monster's turn
- 🎯 **Conditions that bite**: advantage from a helpless target, auto-crits, auto-failed saves
- ✨ **Spellcasting**: 126 SRD spells from cantrips to 9th level -- cantrip scaling, upcasting, saves, conditions and how each one ends
- 🧠 **Campaign memory**: budgeted history with a rolling summary, so a long campaign still fits
- 📊 **Dice probability**: exact odds and expected damage for encounter balance
- 🛡️ **Production middleware**: request IDs, JSON errors, panic recovery, CORS, per-client rate limiting

## Quick Start

### Prerequisites

- Go 1.21+
- MongoDB 7.0+ with transactions (Atlas or replica set)
- An API key for an OpenAI-compatible provider ([Groq](https://console.groq.com/keys) by default)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/Amaburi/dnd_project.git
   cd dnd_project
   ```

2. **Install dependencies**
   ```bash
   make deps
   ```

3. **Configure the application**
   ```bash
   cp configs/config.yaml config.yaml
   # Edit config.yaml with your settings
   ```

4. **Set environment variables**

   Copy `.env.example` to `.env` and fill it in. `make run` sources it automatically,
   because `configs/config.yaml` refers to these as `${VAR}` placeholders.
   ```bash
   cp .env.example .env
   # Fill in MONGODB_URI and GROQ_API_KEY. Generate the operator secret once.
   printf 'DND_API_TOKEN=%s\n' "$(openssl rand -hex 32)" >> .env
   chmod 600 .env
   ```

5. **Run the server**
   ```bash
   make run
   ```

## Operator access and player actions

For an existing installation, add a random `DND_API_TOKEN` to the existing environment.
Startup requires at least 32 characters without whitespace. Keep this value on a trusted server.
All game routes require `Authorization: Bearer <DND_API_TOKEN>`. Only `GET /health`
is public. Use TLS outside localhost. The operator controls every campaign.
Keep the service private until individual accounts and player permissions are implemented.
A browser build must never include the operator secret. Use a trusted backend that checks
the player and campaign before forwarding a permitted action.

- Use one API instance. Simultaneous writes to a campaign return HTTP 409 on that instance.
  Encounter saves and player turns also check stored versions. Do not rely on those checks
  to coordinate unrelated endpoints on multiple instances.
- Send a fresh UUID as `Idempotency-Key` on each new `POST /api/v1/campaigns/:id/actions`.
  This optional header enables deduplication while the campaign retains the event.
  Reuse the same key after an uncertain response. A duplicate, busy campaign or stale
  version returns 409. Refresh state and recent events before deciding what to do next.
  Clarifications leave the key unused. Requests without a key have no replay protection.
- The player action commits its state and event after narration in one MongoDB transaction.
  Standalone MongoDB cannot execute this operation. AI charges are outside the transaction.
  Sessionless encounters have no story journal. Enrol characters via the combatants endpoint.
- The API limits bodies to 1 MiB and player input to 4096 characters. Behind a proxy,
  rate limits use the direct peer address until trusted proxy addresses are configured.

## Project Structure

```
dnd-project/
├── cmd/server/main.go           # Composition root: all wiring lives here
├── internal/
│   ├── api/                     # Gin engine, handlers, middleware
│   ├── application/             # Orchestration, testable without a database
│   │   ├── turn/                #   one player sentence, end to end
│   │   ├── encounter/           #   one monster's turn
│   │   ├── memory/              #   what the DM is allowed to remember
│   │   └── story/               #   what recent play opened, written down
│   ├── domain/
│   │   ├── models/              #   entities and the 5e rules as methods
│   │   ├── dice/                #   the only randomness, plus exact probability
│   │   ├── rules/               #   authoritative resolution
│   │   └── combat/              #   turn order and rounds
│   └── infrastructure/          # config, mongodb, ai
├── configs/                     # config.yaml
├── docs/                        # Design docs (older than the code; see CLAUDE.md)
├── examples/                    # Runnable offline AI demo
├── go.mod
└── Makefile
```

Tests live beside the code they test, as Go intends. There is no `pkg/` or `test/`.

## Browser clients (CORS)

The API refuses nothing, but it only sends `Access-Control-Allow-Origin` to origins you
list. Add your UI's origin to `configs/config.yaml`:

```yaml
cors:
  allowed_origins:
    - "http://localhost:5173"   # Vite
    - "http://localhost:3000"   # Next.js / CRA
  allow_credentials: false      # true only if you send cookies
```

Leave the list empty to disable CORS entirely. `["*"]` reflects whatever asks — fine
locally, wrong in production.

Every response carries an `X-Request-ID`; send your own to have it echoed back, which
makes a browser network log line and a server log line the same incident.

Requests are rate limited per client address. Over budget is `429` with a `Retry-After`
header saying how many seconds to wait:

```yaml
rate_limit:
  requests_per_minute: 60   # 0 disables
  burst: 10
```

## API Endpoints

### Campaigns
- `POST /api/v1/campaigns` - Create campaign
- `GET /api/v1/campaigns` - List campaigns
- `GET /api/v1/campaigns/:id` - Get campaign
- `PUT /api/v1/campaigns/:id` - Update campaign
- `DELETE /api/v1/campaigns/:id` - Delete campaign

### Characters
- `POST /api/v1/campaigns/:id/characters` - Create character
- `GET /api/v1/campaigns/:id/characters` - List characters (optional `?q=` name filter)
- `GET /api/v1/campaigns/:id/characters/:char_id` - Get character
- `PUT /api/v1/campaigns/:id/characters/:char_id` - Update character
- `DELETE /api/v1/campaigns/:id/characters/:char_id` - Delete character

### Monsters
- `POST /api/v1/campaigns/:id/monsters` - Create statblock
- `GET /api/v1/campaigns/:id/monsters` - List statblocks (`?q=` name, `?min_cr=`/`?max_cr=` range)
- `POST /api/v1/campaigns/:id/monsters/seed` - Copy the SRD catalogue into the campaign
- `GET /api/v1/campaigns/:id/monsters/:monster_id` - Get statblock
- `PUT /api/v1/campaigns/:id/monsters/:monster_id` - Update statblock
- `DELETE /api/v1/campaigns/:id/monsters/:monster_id` - Delete statblock

### The world

Places, and the things in them a player can act on. Without these the DM narrates furniture
that nothing can touch.

- `POST /api/v1/campaigns/:id/locations` - Create a place with `interactables` and `exits`
- `GET  /api/v1/campaigns/:id/locations` - List them
- `GET  /api/v1/campaigns/:id/locations/:location_id` - The DM's view, hidden things included
- `PUT  /api/v1/campaigns/:id/locations/:location_id` - Edit it
- `GET  /api/v1/campaigns/:id/scene` - **What the party can see** — exactly the block the DM
  is given, with hidden things absent

An interactable names what can be done to it (`search`, `open`, `unlock`, `pull`, `read`, …),
optionally a `discover_dc` for something not yet noticed and an `unlock_dc` for a lock. Play
drives it: `POST /campaigns/:id/actions` with "I search the wine rack" rolls the check,
reveals what the roll beat, and saves it.

`lighting` is `bright` / `dim` / `dark`. Dim is disadvantage on searching; dark blinds anyone
without darkvision.

### Story arcs

Where the campaign is, which is what tells the DM whether to build tension or land it.

- `POST /api/v1/campaigns/:id/arcs` - Create an arc (title, premise, order, thread_ids)
- `GET  /api/v1/campaigns/:id/arcs` - List them in campaign order
- `GET  /api/v1/campaigns/:id/arcs/:arc_id` - One arc, with how many of its storylines are settled
- `POST /api/v1/campaigns/:id/arcs/:arc_id/advance` - setup → rising → climax → resolution
- `POST /api/v1/campaigns/:id/arcs/:arc_id/complete` - `{"disposition": "completed"|"abandoned"|"activated", "how": "..."}`

An arc **cannot be completed while the threads it names are still open** — the response says
which ones to settle first.

### Plot threads and consequences

What the DM owes the party. These feed the prompt directly, so it stops dropping storylines
it opened.

- `POST /api/v1/campaigns/:id/threads` - Open a thread
- `GET  /api/v1/campaigns/:id/threads?status=live` - What is still outstanding
- `GET  /api/v1/campaigns/:id/threads/:thread_id` - One thread with its beats
- `POST /api/v1/campaigns/:id/threads/:thread_id/advance` - Record a development
- `POST /api/v1/campaigns/:id/threads/:thread_id/resolve` - `{"disposition": "resolved"|"abandoned"|"dormant"|"reopened", "how": "..."}`
- `POST /api/v1/campaigns/:id/consequences` - Record something the party set in motion
- `GET  /api/v1/campaigns/:id/consequences?status=pending` - What has not come back around
- `POST /api/v1/campaigns/:id/consequences/:consequence_id/settle` - `{"disposition": "realised"|"averted"|"expired", "outcome": "..."}`
- `POST /api/v1/campaigns/:id/story/review` - Read recent play and write down what it opened.
  One provider call; run it at a session boundary, not every turn.

### NPCs

The people the party meets, and who remember them.

- `POST /api/v1/campaigns/:id/npcs` - Create an NPC (name, role, personality, voice, knowledge)
- `GET /api/v1/campaigns/:id/npcs` - List them, most recently seen first
- `GET /api/v1/campaigns/:id/npcs/:npc_id` - One NPC, with their memory of the party
- `PUT /api/v1/campaigns/:id/npcs/:npc_id` - Edit identity and personality
- `DELETE /api/v1/campaigns/:id/npcs/:npc_id` - Remove one
- `POST /api/v1/campaigns/:id/npcs/:npc_id/describe` - Fill in appearance, voice, mannerisms
  and what they know. **Fills blanks only** — anything already written is yours, and
  disposition and memories are never touched.

Disposition and memories are **earned in play, not editable**: talking to an NPC through
`POST /campaigns/:id/actions` records the meeting, and what the party did moves their
attitude. An NPC who has been threatened will remember it.

### Play

During an active encounter, `POST /campaigns/:id/actions` is **turn-aware**: a character acts
on their own turn, spends their action, bonus action or reaction, and is told plainly when
something is not available ("It is Goblin's turn", "has already used their action this turn").
Talking and saving throws are free and wait for nobody. Outside a fight there is no economy.

Players can say what they mean in ordinary language — "I grab the goblin", "I disengage and
back away from the orcs", "I stab it with my off-hand dagger", "I action surge", "I shoot the
goblin ducking behind the crate" — and the parser maps it onto the rules.
- `POST /api/v1/campaigns/:id/actions` - One player turn: parse, resolve, persist, narrate, log

```json
{ "character_id": "...", "input": "I stab the goblin", "scene": "a damp cellar" }
```

### Combat
- `POST /api/v1/campaigns/:id/encounters` - Create encounter (attached to the active session)
- `GET /api/v1/campaigns/:id/encounters` - List encounters
- `GET /api/v1/campaigns/:id/encounters/active` - The fight under way
- `GET|DELETE /api/v1/campaigns/:id/encounters/:encounter_id` - Get or delete
- `GET /api/v1/campaigns/:id/encounters/:encounter_id/stats` - After-action summary
- `POST /api/v1/campaigns/:id/encounters/:encounter_id/combatants` - Add a character or monster
  (`"surprised": true` for one that did not notice the threat: it loses its first turn)
- `POST /api/v1/campaigns/:id/encounters/:encounter_id/initiative` - Roll initiative and begin
- `POST /api/v1/campaigns/:id/encounters/:encounter_id/resolve-turn` - **Play the current
  monster's turn**: choose, roll, apply, narrate, advance. A player's turn comes back as
  awaiting them rather than being played for them.
- `POST /api/v1/campaigns/:id/encounters/:encounter_id/opportunity-attack` - A declared reaction:
  `{"reactor": "<combatant_id>", "target": "<combatant_id>", "weapon": "Longsword"}`. Spends the
  reaction and advances no one's turn.
- `POST /api/v1/campaigns/:id/encounters/:encounter_id/next-turn` - Advance (ends the fight if decided)
- `POST /api/v1/campaigns/:id/encounters/:encounter_id/end` - End with an outcome

### Sessions
- `POST /api/v1/campaigns/:id/sessions` - Create session (number auto-assigned)
- `GET /api/v1/campaigns/:id/sessions` - List sessions, newest first
- `GET /api/v1/campaigns/:id/sessions/active` - The session currently in progress
- `GET /api/v1/campaigns/:id/sessions/:session_id` - Get session
- `PUT /api/v1/campaigns/:id/sessions/:session_id` - Update session
- `DELETE /api/v1/campaigns/:id/sessions/:session_id` - Delete session and its events
- `POST /api/v1/campaigns/:id/sessions/:session_id/start` - Start (closes any other open session)
- `POST /api/v1/campaigns/:id/sessions/:session_id/end` - End

### Story Events (append-only log)
- `POST /api/v1/campaigns/:id/sessions/:session_id/events` - Append an event
- `GET /api/v1/campaigns/:id/sessions/:session_id/events` - Session log (`?type=` filter)
- `GET /api/v1/campaigns/:id/events/recent` - Recent events plus a rendered context block (`?limit=`)

### Rest

- `POST /api/v1/campaigns/:id/characters/:char_id/rest` - `{"type": "short", "hit_dice": [10]}`
  or `{"type": "long"}`. A long rest needs at least 1 hit point; a short rest does not.

### Dice

Not campaign-scoped — a roll is not campaign state. Rolls that matter to the story are
recorded by the action and combat endpoints instead.

- `POST /api/v1/dice/roll` - Roll any expression: `{"expression": "2d6+3"}`
- `POST /api/v1/dice/d20` - Roll a d20: `{"modifier": 5, "mode": "advantage", "dc": 15}`
  (`mode` and `dc` are optional; with a `dc` the response also carries the outcome and the odds)
- `POST /api/v1/dice/damage` - Roll damage: `{"expression": "1d8+3", "critical": true}`
  (a critical doubles the dice, never the modifier)

Every roll returns each individual die, not just the total: a log showing only a 7 hides
that the player rolled 19 and 7 at disadvantage, which was most of what made the moment.

### Dice probability

These roll nothing. The answers are exact, computed by convolution rather than sampled.

- `GET /api/v1/dice/probability?expression=2d6%2B3&target=10` - the full distribution,
  every total with its `probability`, `at_least` and `at_most`
- `POST /api/v1/dice/probability/check` - `{"dc": 15, "modifier": 5, "mode": "advantage"}`
  → chance of passing, and the lowest die face that does
- `POST /api/v1/dice/probability/attack` - `{"target_ac": 16, "modifier": 7, "damage": "1d8+4", "crit_range": 19}`
  → hit, crit, fumble and **expected damage per attack**, which is the number behind
  "how long does this fight last"

`crit_range` defaults to 20; pass 19 or 18 for a Champion.

### Health Check
- `GET /health` - API health status

## Development

### Running Tests

```bash
make test              # offline: no database, no AI provider, nothing skipped
make demo              # one full turn against a stub, free

# Use a disposable replica set with permission to create and drop test databases.
MONGODB_TEST_URI=mongodb://localhost:27017 make test-integration
MONGODB_TEST_URI=mongodb://localhost:27017 make coverage-all
```

Integration tests sit behind a `integration` build tag rather than skipping themselves, so
the default suite never quietly passes over them.

### Code Linting
```bash
make lint
```

### Project Roadmap

See [docs/IMPLEMENTATION_ROADMAP.md](docs/IMPLEMENTATION_ROADMAP.md) for the detailed implementation plan.

## Architecture

Key design documents:
- [Architecture Overview](docs/ARCHITECTURE.md)
- [Data Models](docs/DATA_MODELS.md)
- [API Design](docs/API_DESIGN.md)
- [AI Integration](docs/AI_INTEGRATION.md)
- [Game Engine](docs/GAME_ENGINE.md)
