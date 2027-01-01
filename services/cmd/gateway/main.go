package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ssuleimenovv/flowscore/services/internal/api"
	"github.com/ssuleimenovv/flowscore/services/internal/auth"
	"github.com/ssuleimenovv/flowscore/services/internal/db"
	"github.com/ssuleimenovv/flowscore/services/internal/event"
	"github.com/ssuleimenovv/flowscore/services/internal/flow"
	"github.com/ssuleimenovv/flowscore/services/internal/insight"
	"github.com/ssuleimenovv/flowscore/services/internal/live"
	"github.com/ssuleimenovv/flowscore/services/internal/mail"
	"github.com/ssuleimenovv/flowscore/services/internal/predict"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/espn"
	"github.com/ssuleimenovv/flowscore/services/internal/provider/statsbomb"
	"github.com/ssuleimenovv/flowscore/services/internal/push"
	"github.com/ssuleimenovv/flowscore/services/internal/season"
	"github.com/ssuleimenovv/flowscore/services/internal/xg"
	"github.com/ssuleimenovv/flowscore/services/internal/youtube"
)

// The demo matches: Premier League 2015/16 games with goals for both sides
const demoMatches = "3754314,3754348,3754305,3754239,3754208,3754174"

// Every setting is a flag with a default for local development. A host such
// as Render sets the environment instead, so each default reads it first.
func main() {
	addr := flag.String("addr", ":"+env("PORT", "8080"), "listen address")
	matchList := flag.String("match", env("FLOWSCORE_MATCH", demoMatches), "StatsBomb match IDs to replay, comma-separated")
	speed := flag.Float64("speed", 40, "1 = real time, 60 = one match minute per second")
	wait := flag.Duration("wait", 3*time.Minute, "how long a match is announced before kick-off")
	rest := flag.Duration("rest", 2*time.Minute, "how long a finished match stays on the list")
	dataDir := flag.String("data", env("FLOWSCORE_DATA", "data/statsbomb"), "folder with the matches, events-<id> and lineups-<id> files")
	matchesFile := flag.String("matches", env("FLOWSCORE_MATCHES", "matches-2-27.json"), "matches file in the data folder")
	modelPath := flag.String("model", env("FLOWSCORE_MODEL", "../ai/prediction/model.json"), "outcome model from ai/prediction/fit.py")
	xgPath := flag.String("xg-model", env("FLOWSCORE_XG_MODEL", "../ai/xg/model.json"), "our xG model from ai/xg/fit.py")
	originList := flag.String("origins", env("FLOWSCORE_ORIGINS", "localhost:5173,*:5173"), "host patterns of the sites allowed to call the API, comma-separated")
	llmModel := flag.String("llm-model", env("FLOWSCORE_LLM_MODEL", "gemini-3.1-flash-lite"), "Gemini model that writes the match analysis")
	llmGap := flag.Duration("llm-gap", 7*time.Second, "pause after each request to the LLM, to stay under its rate limit")
	insights := flag.String("insights", env("FLOWSCORE_INSIGHTS", "demo/insights.json"), "file that keeps the analysis texts between starts")
	espnLeagues := flag.String("espn", env("FLOWSCORE_ESPN", "eng.1"), "ESPN leagues whose real matches to follow, comma-separated; empty for none")
	espnEvery := flag.Duration("espn-every", 30*time.Second, "how often to read ESPN")
	seasonEvery := flag.Duration("season-every", 6*time.Hour, "how often to read the seasons of the ESPN leagues again, for their tables and Flow; 0 for never")

	flag.Parse()

	// Ctrl+C locally, SIGTERM when a host stops or redeploys the container
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	replay := statsbomb.Replay{
		MatchesPath: filepath.Join(*dataDir, *matchesFile),
		EventsDir:   *dataDir,
		Speed:       *speed,
	}
	model, err := predict.Load(*modelPath)
	if err != nil {
		log.Fatalf("outcome model: %v", err)
	}
	xgModel, err := xg.Load(*xgPath)
	if err != nil {
		log.Fatalf("xG model: %v", err)
	}

	agent, err := newAgent(ctx, os.Getenv("GEMINI_API_KEY"), *llmModel, *llmGap, *insights)
	if err != nil {
		log.Fatalf("analysis agent: %v", err)
	}

	// Postgres keeps what must outlive a restart; without DATABASE_URL the
	// server runs as before, from memory only
	var archive *db.Matches
	var users *db.Users
	var codes *db.Codes
	var sessions *db.Sessions
	var follows *db.Follows
	var browsers *db.Push
	if url := os.Getenv("DATABASE_URL"); url != "" {
		pool, err := db.Open(ctx, url)
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer pool.Close()
		archive = &db.Matches{Pool: pool}
		users = &db.Users{Pool: pool}
		codes = &db.Codes{Pool: pool}
		sessions = &db.Sessions{Pool: pool}
		follows = &db.Follows{Pool: pool}
		browsers = &db.Push{Pool: pool}
		log.Print("database: connected, schema up to date")
	}

	pushKeys, sender := pushSender(ctx, browsers)

	hub := live.NewHub()
	store := live.NewStore()
	if archive != nil {
		store.UseArchive(archive)
	}
	params := flow.DefaultParams()

	// Every match gets its own Publisher with the same models
	newPublisher := func(matchID string) *live.Publisher {
		p := live.NewPublisher(hub, store, matchID, params)
		p.UseModel(&model)
		p.UseXG(&xgModel)
		if agent != nil {
			p.UseAgent(agent)
		}
		return p
	}

	ids := strings.Split(*matchList, ",")
	// A match takes 95 minutes of match time; the rounds of the matches are
	// spread evenly over one cycle, so some are always live and some are next
	round := *wait + time.Duration(float64(95*time.Minute) / *speed) + *rest
	for i, raw := range ids {
		id, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			log.Fatalf("match ID %q: %v", raw, err)
		}
		info, err := statsbomb.LoadMatchInfo(replay.MatchesPath, id)
		if err != nil {
			log.Fatal(err)
		}
		publisher := newPublisher(info.ID)
		lineups, err := replay.Lineups(info)
		if err != nil {
			log.Fatalf("lineups of %s: %v", info.ID, err)
		}
		publisher.UseLineups(lineups)

		show := schedule{wait: *wait, rest: *rest, first: 20*time.Second + time.Duration(i)*round/time.Duration(len(ids))}
		go show.run(ctx, hub, publisher, params, info, &replay)
	}

	var leagues []string
	for _, id := range strings.Split(*espnLeagues, ",") {
		// A value pasted into a host's settings may bring a space or a line break
		if id = strings.TrimSpace(id); id != "" {
			leagues = append(leagues, id)
		}
	}

	// The league screens and the ratings of the real matches: each league's
	// season, read once at start and then again now and then, since a match
	// over stays over
	seasons := &season.Seasons{Client: espn.NewClient(), Params: params, XG: &xgModel}
	if len(leagues) > 0 && *seasonEvery > 0 {
		go seasons.Run(ctx, leagues, *seasonEvery)
	}

	if len(leagues) > 0 {
		follow := liveESPN{
			client:  espn.NewClient(),
			leagues: leagues,
			every:   *espnEvery,
			hub:     hub,
			store:   store,
			params:  params,
			archive: archive,

			// A real match predicts from this season's ratings; the demo
			// matches are of 2015/16 and keep the model's own
			newPublisher: func(matchID string) *live.Publisher {
				p := newPublisher(matchID)
				p.UseRatings(seasons)
				if sender != nil {
					p.UseNotifier(sender)
				}
				return p
			},
		}
		go follow.run(ctx)
	}

	origins := strings.Split(*originList, ",")
	mux := http.NewServeMux()
	// The host polls it to know the service is up
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	live.Register(mux, hub, origins)
	api.Register(mux, store)
	api.RegisterLeagues(mux, seasons, leagues)
	api.RegisterTeams(mux, seasons, seasons.Client, leagues)
	api.RegisterPlayers(mux, seasons, seasons.Client, leagues)
	api.RegisterSearch(mux, seasons, leagues)
	api.RegisterPreMatch(mux, store, seasons)
	api.RegisterVideos(mux, clubVideos())
	// Signing up and in need the database to keep the users in
	if users != nil {
		secret := os.Getenv("FLOWSCORE_JWT_SECRET")
		if len(secret) < 32 {
			log.Fatal("FLOWSCORE_JWT_SECRET: set a random secret of at least 32 characters")
		}
		tokens := auth.Tokens{Secret: []byte(secret), TTL: 15 * time.Minute}
		api.Auth{
			Users:    users,
			Codes:    codes,
			Hasher:   auth.Codes{Secret: []byte(secret)},
			Mail:     mailer(),
			Tokens:   tokens,
			Sessions: sessions,
		}.Register(mux)
		api.RegisterFollows(mux, tokens, follows)
		api.RegisterFollowedMatches(mux, tokens, archive)
		api.RegisterPush(mux, tokens, browsers, pushKeys.Public)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.CORS(mux, origins),
		ReadHeaderTimeout: 10 * time.Second, // a client that never finishes its headers is dropped
	}

	// Render sets its public address; locally there is none and nothing to keep awake
	if url := os.Getenv("RENDER_EXTERNAL_URL"); url != "" {
		go keepAwake(ctx, url, 10*time.Minute)
	}

	go func() {
		log.Printf("listening on %s, %d matches on the schedule", *addr, len(ids))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down")

	hub.Close() // WebSocket handlers see their channel closed and return
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

// newAgent starts the agent that writes the match analysis. Without an API
// key it only serves the texts kept in the file; with neither it returns nil,
// and the match screen explains Flow on its own.
func newAgent(ctx context.Context, apiKey, model string, gap time.Duration, file string) (*insight.Agent, error) {
	var writer insight.Writer
	if apiKey != "" {
		g, err := insight.NewGemini(ctx, apiKey, model, "")
		if err != nil {
			return nil, err
		}
		writer = g
	}
	agent := insight.NewAgent(writer, gap)
	if err := agent.UseFile(file); err != nil {
		return nil, err
	}

	switch {
	case writer != nil:
		log.Printf("AI analysis: %d texts kept in %s, new ones by %s", agent.Len(), file, model)
	case agent.Len() > 0:
		log.Printf("AI analysis: %d texts kept in %s; GEMINI_API_KEY is not set, so no new ones", agent.Len(), file)
	default:
		log.Print("GEMINI_API_KEY is not set and no texts are kept: no AI analysis")
		return nil, nil
	}
	go agent.Run(ctx)
	return agent, nil
}

// env returns the environment variable, or fallback when it is not set.
func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// schedule plays one demo match round and round, the way a day of football
// looks on the home screen: announced with a kick-off time, live, finished.
type schedule struct {
	first time.Duration // the wait before the first kick-off, to stagger the matches
	wait  time.Duration
	rest  time.Duration
}

func (s schedule) run(ctx context.Context, hub *live.Hub, publisher *live.Publisher, params flow.Params, info event.Match, replay *statsbomb.Replay) {
	wait := s.first
	for {
		info.KickoffAt = time.Now().Add(wait).UTC()
		publisher.Schedule(info)
		// Viewers of the last round reload, so they see the new kick-off
		hub.CloseMatch(info.ID)
		if !sleep(ctx, wait) {
			return
		}

		// Kick-off goes into the store before the viewers are dropped, so the
		// snapshot they reload is already the live match
		publisher.Start(info)
		hub.CloseMatch(info.ID)
		if err := replayOnce(ctx, publisher, params, info, replay); err != nil {
			log.Printf("replay %s: %v", info.ID, err)
			return
		}
		if !sleep(ctx, s.rest) {
			return
		}
		wait = s.wait
	}
}

// sleep waits for d and reports false if the server is shutting down instead.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func replayOnce(ctx context.Context, publisher *live.Publisher, params flow.Params, info event.Match, replay *statsbomb.Replay) error {
	matchID := info.ID
	events, err := replay.Stream(ctx, matchID)
	if err != nil {
		return err
	}

	engine := flow.Engine{Params: params, Speed: replay.Speed, Tick: 5 * time.Second}
	log.Printf("replaying match %s at x%.0f", matchID, replay.Speed)
	publisher.Run(engine.Run(ctx, matchID, events))
	log.Printf("match %s finished", matchID)
	return nil
}

// mailer sends the codes through Mailjet or Brevo, whichever is set up;
// until then, and locally, they go to this log
func mailer() mail.Sender {
	from := os.Getenv("FLOWSCORE_MAIL_FROM")
	if key, secret := os.Getenv("MAILJET_API_KEY"), os.Getenv("MAILJET_SECRET_KEY"); key != "" && secret != "" && from != "" {
		log.Print("mail: codes go out through Mailjet")
		return mail.Mailjet{Key: key, Secret: secret, From: from}
	}
	if key := os.Getenv("BREVO_API_KEY"); key != "" && from != "" {
		log.Print("mail: codes go out through Brevo")
		return mail.Brevo{Key: key, From: from}
	}
	log.Print("mail: no mail service is set up, codes go to this log")
	return mail.Log{}
}

// clubVideos is YouTube when its key is set; nil without one, and then no
// club has videos
func clubVideos() api.Videos {
	key := os.Getenv("YOUTUBE_API_KEY")
	if key == "" {
		log.Print("YOUTUBE_API_KEY is not set: no club videos")
		return nil
	}
	return youtube.Client{Key: key}
}

// pushSender sends the push notifications when its keys are set and there is
// a database with the browsers; nil otherwise. Keys that do not fit turn it
// off too: the rest of the server does not need them.
func pushSender(ctx context.Context, browsers *db.Push) (push.Keys, *push.Sender) {
	keys := push.Keys{Public: os.Getenv("FLOWSCORE_VAPID_PUBLIC"), Private: os.Getenv("FLOWSCORE_VAPID_PRIVATE")}
	if browsers == nil || keys.Private == "" {
		log.Print("push: no database or no FLOWSCORE_VAPID keys, no notifications")
		return push.Keys{}, nil
	}
	if err := keys.Check(); err != nil {
		log.Printf("push: FLOWSCORE_VAPID keys: %v; no notifications", err)
		return push.Keys{}, nil
	}
	log.Print("push: notifications are on")
	return keys, push.NewSender(ctx, browsers, keys, env("FLOWSCORE_SITE", "https://flowscore-pi.vercel.app"))
}
