package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/lmittmann/tint"
	"github.com/modfin/bellman"
	"github.com/modfin/bellman/models"
	"github.com/modfin/bellman/models/decide"
	"github.com/modfin/bellman/models/embed"
	"github.com/modfin/bellman/models/gen"
	"github.com/modfin/bellman/services/anthropic"
	"github.com/modfin/bellman/services/fireworks"
	"github.com/modfin/bellman/services/gemini"
	"github.com/modfin/bellman/services/ollama"
	"github.com/modfin/bellman/services/omlx"
	"github.com/modfin/bellman/services/openai"
	"github.com/modfin/bellman/services/typesafe"
	"github.com/modfin/bellman/services/vertexai"
	"github.com/modfin/bellman/services/vllm"
	"github.com/modfin/bellman/services/voyageai"
	"github.com/modfin/bellman/services/xai"
	"github.com/modfin/clix"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/push"
	slogchi "github.com/samber/slog-chi"
	"github.com/urfave/cli/v2"
)

var logger *slog.Logger

var instance = strings.ReplaceAll(uuid.New().String(), "-", "")[:16]

func main() {
	app := &cli.App{
		Name: "bellman wep api server",
		Flags: []cli.Flag{

			&cli.IntFlag{
				Name:    "http-port",
				EnvVars: []string{"BELLMAN_HTTP_PORT"},
				Value:   8080,
			},
			&cli.IntFlag{
				Name:    "internal-http-port",
				EnvVars: []string{"BELLMAN_INTERNAL_HTTP_PORT"},
				Value:   8081,
			},
			&cli.StringFlag{
				Name:    "log-format",
				EnvVars: []string{"BELLMAN_LOG_FORMAT"},
				Value:   "json",
				Usage:   "log format, json, text or color",
			},
			&cli.StringFlag{
				Name:    "log-level",
				EnvVars: []string{"BELLMAN_LOG_LEVEL"},
				Value:   "INFO",
				Usage:   "Levels are DEBUG, INFO, WARN, ERROR",
			},

			&cli.StringSliceFlag{
				Name:    "api-key",
				EnvVars: []string{"BELLMAN_API_KEY"},
				Usage:   "use this variable OR api-key-json-config to set valid api keys.",
			},
			&cli.StringFlag{
				Name:    "api-key-json-config",
				EnvVars: []string{"BELLMAN_API_KEY_JSON_CONFIG"},
				Usage:   "JSON configuration for api keys. Example: '[{\"id\":\"key1\",\"key\":\"abcd1234\",\"disable_gen\":false,\"disable_embed\":true, \"rate_limit\": {\"burst_tokens\": 10000, \"burst_window\": \"1m\", \"sustained_tokens\": 1000000, \"sustained_window\": \"1h\"}}]'",
			},
			&cli.StringFlag{
				Name:    "api-prefix",
				EnvVars: []string{"BELLMAN_API_PREFIX"},
			},

			&cli.StringFlag{
				Name:    "anthropic-key",
				EnvVars: []string{"BELLMAN_ANTHROPIC_KEY"},
			},

			&cli.StringFlag{
				Name:    "gemini-key",
				EnvVars: []string{"BELLMAN_GEMINI_KEY", "GEMINI_API_KEY"},
				Usage:   "Gemini API key for the Google Decisions API",
			},

			&cli.StringFlag{
				Name:    "google-project",
				EnvVars: []string{"BELLMAN_GOOGLE_PROJECT"},
				Usage:   "The project which should be billed / it is executed in",
			},
			&cli.StringFlag{
				Name:    "google-region",
				EnvVars: []string{"BELLMAN_GOOGLE_REGION"},
				Usage:   "The region where the models are deployed, eg europe-north1",
			},
			&cli.StringFlag{
				Name:    "google-credential",
				EnvVars: []string{"BELLMAN_GOOGLE_CREDENTIAL"},
				Usage:   "Content of a service account key file, a json object. If not provided, default credentials will be used from environment. ie if its deployed on GCP",
			},
			&cli.StringFlag{
				Name:    "google-embed-models",
				EnvVars: []string{"BELLMAN_GOOGLE_EMBED_MODELS"},
				Usage: `A json array containing objects with the name of the model, 
	eg [{"name": "text-embedding-005"}]. If not provided, all default models will be loaded. 
	If provided, only the models in the array will be loaded.`,
			},

			&cli.StringFlag{
				Name:    "openai-key",
				EnvVars: []string{"BELLMAN_OPENAI_KEY"},
			},

			&cli.StringFlag{
				Name:    "voyageai-key",
				EnvVars: []string{"BELLMAN_VOYAGEAI_KEY"},
			},

			&cli.StringFlag{
				Name:    "ollama-url",
				EnvVars: []string{"BELLMAN_OLLAMA_URL"},
				Usage:   `The url of the ollama service, eg http://localhost:11434`,
			},

			&cli.StringSliceFlag{
				Name:    "vllm-url",
				EnvVars: []string{"BELLMAN_VLLM_URL"},
				Usage:   `The url of the vllm service, eg http://localhost:8000`,
			},
			&cli.StringSliceFlag{
				Name:    "vllm-model",
				EnvVars: []string{"BELLMAN_VLLM_MODEL"},
				Usage:   `The model loaded on url, has to be in the same order as vllm-url. Supports * if you want to direct all requests to the same url.`,
			},

			&cli.StringFlag{
				Name:    "fireworks-key",
				EnvVars: []string{"BELLMAN_FIREWORKS_KEY"},
			},

			&cli.StringFlag{
				Name:    "xai-key",
				EnvVars: []string{"BELLMAN_XAI_KEY"},
			},

			&cli.StringFlag{
				Name:    "typesafe-key",
				EnvVars: []string{"BELLMAN_TYPESAFE_KEY"},
			},

			&cli.StringFlag{
				Name:    "omlx-url",
				EnvVars: []string{"BELLMAN_OMLX_URL"},
				Usage:   `The url of the oMLX service, eg http://localhost:8000`,
			},
			&cli.StringFlag{
				Name:    "omlx-key",
				EnvVars: []string{"BELLMAN_OMLX_KEY"},
				Usage:   `Optional API key, when the oMLX server is started with --api-key`,
			},

			&cli.BoolFlag{
				Name:    "disable-gen-models",
				EnvVars: []string{"BELLMAN_DISABLE_GEN_MODELS"},
			},
			&cli.BoolFlag{
				Name:    "disable-embed-models",
				EnvVars: []string{"BELLMAN_DISABLE_EMBED_MODELS"},
			},
			&cli.BoolFlag{
				Name:    "disable-decide-models",
				EnvVars: []string{"BELLMAN_DISABLE_DECIDE_MODELS"},
			},

			&cli.StringFlag{
				Name:    "prometheus-metrics-basic-auth",
				EnvVars: []string{"BELLMAN_PROMETHEUS_METRICS_BASIC_AUTH"},
				Usage:   "protects /metrics endpoint, format is 'user:password'. /metrics not enabled if not set. No basic auth is just a colon, eg ':'",
			},
			&cli.StringFlag{
				Name:    "prometheus-push-url",
				EnvVars: []string{"BELLMAN_PROMETHEUS_PUSH_URL"},
				Usage:   "Use https://user:password@example.com to push metrics to prometheus push gateway",
			},
		},

		Action: func(context *cli.Context) error {
			setLogging(context)
			logger.Info("Start", "action", "parsing config")
			cfg := clix.Parse[Config](context)
			if cfg.ApiKeys != nil && cfg.ApiKeyJsonConfig != "" {
				return fmt.Errorf("cannot use both api-key and api-key-json-config")
			}
			var apiKeys []ApiKeyConfig
			var apiKeyConfigs map[string]ApiKeyConfig
			if cfg.ApiKeyJsonConfig != "" {
				err := json.Unmarshal([]byte(cfg.ApiKeyJsonConfig), &apiKeys)
				if err != nil {
					return fmt.Errorf("could not parse api-key-json-config, %w", err)
				}
			}
			if cfg.ApiKeys != nil {
				for _, key := range cfg.ApiKeys {
					// create hash of the key as id
					h := sha256.New()
					_, _ = h.Write([]byte(key))
					sum := h.Sum(nil)
					apiKeys = append(apiKeys, ApiKeyConfig{
						Id:  base64.RawURLEncoding.EncodeToString(sum),
						Key: key,
					})
				}
			}
			apiKeyConfigs = make(map[string]ApiKeyConfig)
			for _, apiKey := range apiKeys {
				// check for duplicate keys
				for _, existingKey := range apiKeyConfigs {
					if existingKey.Key == apiKey.Key {
						return fmt.Errorf("duplicate api key found: %s", apiKey.Key)
					}
					if existingKey.Id == apiKey.Id {
						return fmt.Errorf("duplicate api key id found: %s", apiKey.Id)
					}
				}
				apiKeyConfigs[apiKey.Key] = apiKey
			}

			return serve(cfg, apiKeyConfigs)
		},
	}
	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func setLogging(ctx *cli.Context) {

	level := slog.Level(0)
	err := level.UnmarshalText([]byte(ctx.String("log-level")))
	if err != nil {
		panic(fmt.Errorf("could not parse log level, %w", err))
	}

	switch ctx.String("log-format") {
	case "color":
		slog.SetDefault(slog.New(
			tint.NewHandler(os.Stdout, &tint.Options{
				Level:      level,
				TimeFormat: time.DateTime,
			}),
		))
	case "text":
		fmt.Println("json")
		slog.SetDefault(slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				Level: level,
			})))
	default:
		fmt.Println("json")
		slog.SetDefault(slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: level,
			})))
	}
	logger = slog.Default().With("instance", instance)
}

func httpErr(w http.ResponseWriter, err error, code int) {
	type errResp struct {
		Error string `json:"error"`
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(errResp{Error: err.Error()})
}

type GoogleConfig struct {
	Credentials string `cli:"google-credential"`
	Project     string `cli:"google-project"`
	Region      string `cli:"google-region"`
}

type Config struct {
	ApiKeys          []string `cli:"api-key"`
	ApiKeyJsonConfig string   `cli:"api-key-json-config"`
	ApiPrefix        string   `cli:"api-prefix"`

	HttpPort         int `cli:"http-port"`
	InternalHttpPort int `cli:"internal-http-port"`

	DisableGenModels    bool `cli:"disable-gen-models"`
	DisableEmbedModels  bool `cli:"disable-embed-models"`
	DisableDecideModels bool `cli:"disable-decide-models"`

	AnthropicKey string `cli:"anthropic-key"`
	OpenAiKey    string `cli:"openai-key"`
	GeminiKey    string `cli:"gemini-key"`
	Google       GoogleConfig
	VoyageAiKey  string   `cli:"voyageai-key"`
	OllamaURL    string   `cli:"ollama-url"`
	VLLMURL      []string `cli:"vllm-url"`
	VLLMModel    []string `cli:"vllm-model"`
	FireworksKey string   `cli:"fireworks-key"`
	XAiKey       string   `cli:"xai-key"`
	TypeSafeKey  string   `cli:"typesafe-key"`
	OMLXURL      string   `cli:"omlx-url"`
	OMLXKey      string   `cli:"omlx-key"`

	PrometheusPushUrl string `cli:"prometheus-push-url"`
}

type ApiKeyConfig struct {
	Id            string           `json:"id"`
	Key           string           `json:"key"`
	DisableGen    bool             `json:"disable_gen"`
	DisableEmbed  bool             `json:"disable_embed"`
	DisableDecide bool             `json:"disable_decide"`
	RateLimit     *RateLimitConfig `json:"rate_limit"`
}

type featureType string

const (
	featureTypeGen    featureType = "gen"
	featureTypeEmbed  featureType = "embed"
	featureTypeDecide featureType = "decide"
)

func auth(apiKeyConfigs map[string]ApiKeyConfig, feature featureType) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")

			header = strings.TrimPrefix(header, "Bearer ")

			if header == "" {
				httpErr(w, fmt.Errorf("missing authorization header"), http.StatusUnauthorized)
				return
			}

			if len(apiKeyConfigs) == 0 {
				httpErr(w, fmt.Errorf("no api keys configured"), http.StatusUnauthorized)
				return
			}

			name, key, found := strings.Cut(header, "_")

			if !found {
				httpErr(w, fmt.Errorf("invalid authorization header, expected format {name}_{key}"), http.StatusUnauthorized)
				return
			}
			apiKeyConfig, ok := apiKeyConfigs[key]
			if !ok { // constant compare?
				time.Sleep(time.Duration(rand.Int63n(300)) * time.Millisecond)
				httpErr(w, fmt.Errorf("invalid api key"), http.StatusUnauthorized)
				return
			}
			// Check if feature is disabled for this key
			if feature == featureTypeGen && apiKeyConfig.DisableGen {
				httpErr(w, fmt.Errorf("generation feature is disabled for this api key"), http.StatusForbidden)
				return
			}
			if feature == featureTypeEmbed && apiKeyConfig.DisableEmbed {
				httpErr(w, fmt.Errorf("embedding feature is disabled for this api key"), http.StatusForbidden)
				return
			}
			if feature == featureTypeDecide && apiKeyConfig.DisableDecide {
				httpErr(w, fmt.Errorf("decision feature is disabled for this api key"), http.StatusForbidden)
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(ctx, "api-key-name", name)
			ctx = context.WithValue(ctx, "api-key-id", apiKeyConfig.Id)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}

func serve(cfg Config, apiKeyConfigs map[string]ApiKeyConfig) error {
	var err error
	logger.Info("Start", "action", "setting up ai proxy", "keys", len(apiKeyConfigs))
	proxy, err := setupProxy(cfg)
	if err != nil {
		return fmt.Errorf("could not setup proxy, %w", err)
	}

	// Setup rate limiter
	rateLimiter, err := NewRateLimiter(apiKeyConfigs)
	if err != nil {
		return fmt.Errorf("could not setup rate limiter, %w", err)
	}
	if !rateLimiter.disabled {
		logger.Info("Rate limiting enabled for api keys", "keys", len(rateLimiter.limits))
	}

	h := chi.NewRouter()

	r := func() *chi.Mux {
		apiPrefix := strings.TrimSpace(cfg.ApiPrefix)
		if apiPrefix == "" {
			return h
		}
		r := chi.NewRouter()
		h.Mount(apiPrefix, r)
		logger.Info("Start", "using api-prefix", apiPrefix)
		return r
	}()

	r.Use(middleware.Recoverer)
	r.Use(slogchi.New(logger))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	if !cfg.DisableEmbedModels {
		r.Route("/embed", Embed(proxy, apiKeyConfigs, rateLimiter))
	}
	if !cfg.DisableGenModels {
		r.Route("/gen", Gen(proxy, apiKeyConfigs, rateLimiter))
	}
	if !cfg.DisableDecideModels {
		r.Route("/decide", Decide(proxy, apiKeyConfigs, rateLimiter))
	}

	server := &http.Server{Addr: fmt.Sprintf(":%d", cfg.HttpPort), Handler: h, IdleTimeout: 2 * time.Minute}
	go func() {
		logger.Info("Start", "action", "starting server", "port", cfg.HttpPort)
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	internalH := chi.NewRouter()
	internalH.Handle("/metrics", promhttp.Handler())
	internalServer := &http.Server{Addr: fmt.Sprintf(":%d", cfg.InternalHttpPort), Handler: internalH}
	go func() {
		logger.Info("Start", "action", "starting internal server", "port", cfg.InternalHttpPort)
		err := internalServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http internal server error", "err", err)
		}
	}()

	var pusher *PromPusher
	if cfg.PrometheusPushUrl != "" {
		pusher = &PromPusher{
			uri:     cfg.PrometheusPushUrl,
			stopped: make(chan struct{}),
			done:    make(chan struct{}),
		}
		go pusher.Start()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	term := <-sig
	logger.Info("Shutdown", "action", "got signal", "signal", term)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Info("Shutdown", "action", "shutting down http server")
	_ = server.Shutdown(ctx)
	_ = internalServer.Shutdown(ctx)

	if pusher != nil {
		logger.Info("Shutdown", "action", "shutting down prometheus pusher")
		_ = pusher.Stop(ctx)
	}
	logger.Info("Shutdown", "action", "termination complete")

	return nil
}

type PromPusher struct {
	uri     string
	stopped chan struct{}
	done    chan struct{}
}

func (p *PromPusher) Start() {
	var stopped bool

	for {
		if stopped {
			return
		}
		select {
		case <-p.stopped:
			stopped = true
		case <-time.After(30 * time.Second):
		}

		u, err := url.Parse(p.uri)
		if err != nil {
			logger.Error("[prometheus] could not parse prometheus url", "err", err)
			continue
		}

		user := u.User
		u.User = nil
		pusher := push.New(u.String(), "bellmand").
			Gatherer(prometheus.DefaultGatherer).
			Grouping("instance", instance)
		if user != nil {
			pass, _ := user.Password()
			pusher = pusher.BasicAuth(user.Username(), pass)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		logger.Info("[prometheus] pushing metrics")
		err = pusher.PushContext(ctx)
		cancel()
		if err != nil {
			logger.Error("[prometheus] could not push metrics to prometheus", "err", err)
		}
	}
}

func (p *PromPusher) Stop(ctx context.Context) error {
	close(p.stopped)
	select {
	case <-p.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

func Gen(proxy *bellman.Proxy, apiKeyConfigs map[string]ApiKeyConfig, rateLimiter *RateLimiter) func(r chi.Router) {

	var reqCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_gen_request_count",
			Help:        "Number of request per key",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose"},
	)

	var tokensCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_gen_token_count",
			Help:        "Number of tokens processed by model and key; cache_read_input and cache_creation_input are subsets of input",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose", "type"},
	)

	var streamReqCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_gen_stream_request_count",
			Help:        "Number of streaming request per key",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose"},
	)

	var streamTokensCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_gen_stream_token_count",
			Help:        "Number of tokens processed by model and key in streaming mode; cache_read_input and cache_creation_input are subsets of input",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose", "type"},
	)
	prometheus.MustRegister(reqCounter, tokensCounter, streamReqCounter, streamTokensCounter)

	return func(r chi.Router) {
		r.Use(auth(apiKeyConfigs, featureTypeGen))

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {

			body, err := io.ReadAll(r.Body)
			if err != nil {
				err = fmt.Errorf("could not read request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}

			req, err := decodeGenRequest(body)
			if err != nil {
				err = fmt.Errorf("could not decode request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}

			apiKeyId := r.Context().Value("api-key-id").(string)
			keyName := r.Context().Value("api-key-name").(string)

			if !rateLimiter.HasCapacity(apiKeyId) {
				logger.Warn("rate limit exceeded (pre-check)",
					"apiKeyId", apiKeyId,
					"key", keyName,
					"model", req.Model.FQN(),
					"purpose", req.Purpose,
				)
				httpErr(w, fmt.Errorf("rate limit exceeded"), http.StatusTooManyRequests)
				return
			}

			generator, err := proxy.Gen(req.Model)
			if err != nil {
				err = fmt.Errorf("could not get generator, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			generator = generator.SetConfig(req.Request).WithContext(r.Context())
			response, err := generator.Prompt(req.Prompts...)
			if err != nil {
				logger.Error("gen request", "err", err, "apiKeyId", apiKeyId, "key", keyName)
				err = fmt.Errorf("could not generate text, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			// Consume actual tokens used
			rateLimiter.Consume(apiKeyId, response.Metadata.TotalTokens)

			logger.Info("gen request",
				"apiKeyId", apiKeyId,
				"key", keyName,
				"model", req.Model.FQN(),
				"purpose", req.Purpose,
				"token-input", response.Metadata.InputTokens,
				"token-cache-read-input", response.Metadata.CacheReadInputTokens,
				"token-cache-creation-input", response.Metadata.CacheCreationInputTokens,
				"token-thinking", response.Metadata.ThinkingTokens,
				"token-output", response.Metadata.OutputTokens,
				"token-total", response.Metadata.TotalTokens,
			)

			// Taking some metrics...
			reqCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose).Inc()
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "total").Add(float64(response.Metadata.TotalTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "input").Add(float64(response.Metadata.InputTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "cache_read_input").Add(float64(response.Metadata.CacheReadInputTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "cache_creation_input").Add(float64(response.Metadata.CacheCreationInputTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "thinking").Add(float64(response.Metadata.ThinkingTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "output").Add(float64(response.Metadata.OutputTokens))

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(response)

		})

		r.Post("/stream", func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				err = fmt.Errorf("could not read request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}

			req, err := decodeGenRequest(body)
			if err != nil {
				err = fmt.Errorf("could not decode request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}

			// Force streaming mode
			req.Stream = true

			apiKeyId := r.Context().Value("api-key-id").(string)
			keyName := r.Context().Value("api-key-name").(string)

			if !rateLimiter.HasCapacity(apiKeyId) {
				logger.Warn("rate limit exceeded (pre-check)",
					"apiKeyId", apiKeyId,
					"key", keyName,
					"model", req.Model.FQN(),
					"purpose", req.Purpose,
				)
				httpErr(w, fmt.Errorf("rate limit exceeded"), http.StatusTooManyRequests)
				return
			}

			generator, err := proxy.Gen(req.Model)
			if err != nil {
				err = fmt.Errorf("could not get generator, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			generator = generator.SetConfig(req.Request).WithContext(r.Context())

			// Get streaming response
			stream, err := generator.Stream(req.Prompts...)
			if err != nil {
				logger.Error("gen stream request", "err", err, "apiKeyId", apiKeyId, "key", keyName)
				err = fmt.Errorf("could not start streaming, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			logger.Info("gen stream request",
				"apiKeyId", apiKeyId,
				"key", keyName,
				"model", req.Model.FQN(),
				"purpose", req.Purpose,
			)

			// Set SSE headers
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Cache-Control")

			// Ensure the response is flushed immediately
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

			// Track metrics from final metadata frame
			tokenMetadata := models.Metadata{Model: req.Model.FQN()}

			// Process streaming responses
			for streamResp := range stream {
				// Handle context cancellation
				select {
				case <-r.Context().Done():
					logger.Info("gen stream cancelled", "apiKeyId", apiKeyId, "key", keyName, "model", req.Model.FQN())
					return
				default:
				}

				// Update metrics
				if streamResp.Type == gen.TYPE_METADATA && streamResp.Metadata != nil {
					tokenMetadata = *streamResp.Metadata
				}

				// Convert to SSE format
				data, err := json.Marshal(streamResp)
				if err != nil {
					logger.Error("gen stream marshal error", "apiKeyId", apiKeyId, "key", keyName, "err", err)
					continue
				}

				// Write SSE event
				_, err = fmt.Fprintf(w, "data: %s\n\n", data)
				if err != nil {
					logger.Error("gen stream write error", "apiKeyId", apiKeyId, "key", keyName, "err", err)
					break
				}

				// Flush the response
				if flusher, ok := w.(http.Flusher); ok {
					flusher.Flush()
				}

				// Check for end of stream
				if streamResp.Type == "EOF" {
					break
				}
			}

			totalTokens := tokenMetadata.TotalTokens
			if totalTokens == 0 {
				totalTokens = tokenMetadata.InputTokens + tokenMetadata.ThinkingTokens + tokenMetadata.OutputTokens
			}
			modelName := tokenMetadata.Model
			if modelName == "" {
				modelName = req.Model.FQN()
			}

			// Consume actual tokens used (using API key for rate limiting)
			rateLimiter.Consume(apiKeyId, totalTokens)

			// Log final metrics
			logger.Info("gen stream completed",
				"apiKeyId", apiKeyId,
				"key", keyName,
				"model", req.Model.FQN(),
				"purpose", req.Purpose,
				"token-input", tokenMetadata.InputTokens,
				"token-cache-read-input", tokenMetadata.CacheReadInputTokens,
				"token-cache-creation-input", tokenMetadata.CacheCreationInputTokens,
				"token-thinking", tokenMetadata.ThinkingTokens,
				"token-output", tokenMetadata.OutputTokens,
				"token-total", totalTokens,
			)

			// Update metrics
			streamReqCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose).Inc()
			streamTokensCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose, "total").Add(float64(totalTokens))
			streamTokensCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose, "input").Add(float64(tokenMetadata.InputTokens))
			streamTokensCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose, "cache_read_input").Add(float64(tokenMetadata.CacheReadInputTokens))
			streamTokensCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose, "cache_creation_input").Add(float64(tokenMetadata.CacheCreationInputTokens))
			streamTokensCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose, "thinking").Add(float64(tokenMetadata.ThinkingTokens))
			streamTokensCounter.WithLabelValues(modelName, apiKeyId, keyName, req.Purpose, "output").Add(float64(tokenMetadata.OutputTokens))
		})
	}
}

func Decide(proxy *bellman.Proxy, apiKeyConfigs map[string]ApiKeyConfig, rateLimiter *RateLimiter) func(r chi.Router) {

	var reqCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_decide_request_count",
			Help:        "Number of decision requests per key",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose"},
	)

	var questionCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_decide_question_count",
			Help:        "Number of questions answered by model and key",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose"},
	)

	var tokensCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_decide_token_count",
			Help:        "Number of tokens processed by model and key",
			ConstLabels: nil,
		},
		[]string{"model", "key_id", "key_name", "purpose", "type"},
	)
	prometheus.MustRegister(reqCounter, questionCounter, tokensCounter)

	return func(r chi.Router) {
		r.Use(auth(apiKeyConfigs, featureTypeDecide))

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			var req decide.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				err = fmt.Errorf("could not decode request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}
			req.Ctx = r.Context()

			if err := req.Validate(); err != nil {
				err = fmt.Errorf("invalid request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}

			apiKeyId := r.Context().Value("api-key-id").(string)
			keyName := r.Context().Value("api-key-name").(string)

			if !rateLimiter.HasCapacity(apiKeyId) {
				logger.Warn("rate limit exceeded (pre-check)",
					"apiKeyId", apiKeyId,
					"key", keyName,
					"model", req.Model.FQN(),
					"purpose", req.Purpose,
				)
				httpErr(w, fmt.Errorf("rate limit exceeded"), http.StatusTooManyRequests)
				return
			}

			response, err := proxy.Decide(&req)
			if err != nil {
				logger.Error("decide request", "err", err, "apiKeyId", apiKeyId, "key", keyName)
				err = fmt.Errorf("could not decide, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			rateLimiter.Consume(apiKeyId, response.Metadata.TotalTokens)

			logger.Info("decide request",
				"apiKeyId", apiKeyId,
				"key", keyName,
				"model", req.Model.FQN(),
				"purpose", req.Purpose,
				"questions", len(req.Questions),
				"token-input", response.Metadata.InputTokens,
				"token-output", response.Metadata.OutputTokens,
				"token-total", response.Metadata.TotalTokens,
			)

			// Taking some metrics...
			reqCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose).Inc()
			questionCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose).Add(float64(len(req.Questions)))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "total").Add(float64(response.Metadata.TotalTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "input").Add(float64(response.Metadata.InputTokens))
			tokensCounter.WithLabelValues(response.Metadata.Model, apiKeyId, keyName, req.Purpose, "output").Add(float64(response.Metadata.OutputTokens))

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(response)
		})
	}
}

func Embed(proxy *bellman.Proxy, apiKeyConfigs map[string]ApiKeyConfig, rateLimiter *RateLimiter) func(r chi.Router) {

	var reqCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_embed_request_count",
			Help:        "Number of request per key",
			ConstLabels: nil,
		},
		[]string{"model", "key", "purpose"},
	)

	var tokensCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name:        "bellman_embed_token_count",
			Help:        "Number of token processed by model and key",
			ConstLabels: nil,
		},
		[]string{"model", "key", "purpose"},
	)
	prometheus.MustRegister(reqCounter, tokensCounter)

	return func(r chi.Router) {
		r.Use(auth(apiKeyConfigs, featureTypeEmbed))

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			var req embed.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				err = fmt.Errorf("could not decode request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}
			req.Ctx = r.Context()

			apiKeyId := r.Context().Value("api-key-id").(string)
			keyName := r.Context().Value("api-key-name").(string)

			if !rateLimiter.HasCapacity(apiKeyId) {
				logger.Warn("rate limit exceeded (pre-check)",
					"key", keyName,
					"model", req.Model.FQN(),
					"purpose", req.Purpose,
				)
				httpErr(w, fmt.Errorf("rate limit exceeded"), http.StatusTooManyRequests)
				return
			}

			response, err := proxy.Embed(&req)
			if err != nil {
				err = fmt.Errorf("could not embed text, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			rateLimiter.Consume(apiKeyId, response.Metadata.TotalTokens)

			logger.Info("embed request",
				"apiKeyId", apiKeyId,
				"key", keyName,
				"model", req.Model.FQN(),
				"purpose", req.Purpose,
				"texts", len(req.Texts),
				"token-total", response.Metadata.TotalTokens,
			)

			// Taking some metrics...
			reqCounter.WithLabelValues(response.Metadata.Model, keyName, req.Purpose).Inc()
			tokensCounter.WithLabelValues(response.Metadata.Model, keyName, req.Purpose).Add(float64(response.Metadata.TotalTokens))

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(response)

		})

		r.Post("/document", func(w http.ResponseWriter, r *http.Request) {
			var req embed.DocumentRequest
			err := json.NewDecoder(r.Body).Decode(&req)
			if err != nil {
				err = fmt.Errorf("could not decode request, %w", err)
				httpErr(w, err, http.StatusBadRequest)
				return
			}
			req.Ctx = r.Context()

			apiKeyId := r.Context().Value("api-key-id").(string)
			keyName := r.Context().Value("api-key-name").(string)

			if !rateLimiter.HasCapacity(apiKeyId) {
				logger.Warn("rate limit exceeded (pre-check)",
					"apiKeyId", apiKeyId,
					"key", keyName,
					"model", req.Model.FQN(),
					"purpose", req.Purpose,
				)
				httpErr(w, fmt.Errorf("rate limit exceeded"), http.StatusTooManyRequests)
				return
			}

			response, err := proxy.EmbedDocument(&req)
			if err != nil {
				err = fmt.Errorf("could not embed text, %w", err)
				httpErr(w, err, http.StatusInternalServerError)
				return
			}

			rateLimiter.Consume(apiKeyId, response.Metadata.TotalTokens)

			logger.Info("embed document request",
				"apiKeyId", apiKeyId,
				"key", keyName,
				"model", req.Model.FQN(),
				"purpose", req.Purpose,
				"chunks", len(req.DocumentChunks),
				"token-total", response.Metadata.TotalTokens,
			)

			reqCounter.WithLabelValues(response.Metadata.Model, keyName, req.Purpose).Inc()
			tokensCounter.WithLabelValues(response.Metadata.Model, keyName, req.Purpose).Add(float64(response.Metadata.TotalTokens))

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(response)

		})
	}
}

func setupProxy(cfg Config) (*bellman.Proxy, error) {

	proxy := bellman.NewProxy()

	if cfg.AnthropicKey != "" {
		client := anthropic.New(cfg.AnthropicKey)

		proxy.RegisterGen(client)

		logger.Info("Start", "action", "[gen] adding provider", "provider", client.Provider())

	}
	if cfg.OpenAiKey != "" {
		client := openai.New(cfg.OpenAiKey)

		proxy.RegisterGen(client)
		proxy.RegisterEmbeder(client)
		proxy.RegisterDecider(client)
		logger.Info("Start", "action", "[gen] adding provider", "provider", client.Provider())
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
		logger.Info("Start", "action", "[decide] adding provider", "provider", client.Provider())
	}

	if cfg.TypeSafeKey != "" {
		client := typesafe.New(cfg.TypeSafeKey)
		proxy.RegisterDecider(client)
		logger.Info("Start", "action", "[decide] adding provider", "provider", client.Provider())
	}

	if cfg.GeminiKey != "" {
		client := gemini.New(cfg.GeminiKey)
		proxy.RegisterDecider(client)
		logger.Info("Start", "action", "[decide] adding provider", "provider", client.Provider())
	}

	if cfg.Google.Region != "" && cfg.Google.Project != "" {
		var err error
		client, err := vertexai.New(vertexai.GoogleConfig{
			Project:    cfg.Google.Project,
			Region:     cfg.Google.Region,
			Credential: cfg.Google.Credentials,
		})
		if err != nil {
			return nil, err
		}

		proxy.RegisterGen(client)
		proxy.RegisterEmbeder(client)
		logger.Info("Start", "action", "[gen] adding provider", "provider", client.Provider())
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
	}

	if cfg.VoyageAiKey != "" {
		client := voyageai.New(cfg.VoyageAiKey)
		proxy.RegisterEmbeder(client)
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
	}

	if cfg.OllamaURL != "" {
		client := ollama.New(cfg.OllamaURL)

		proxy.RegisterGen(client)
		proxy.RegisterEmbeder(client)
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
	}
	if len(cfg.VLLMURL) > 0 {
		if len(cfg.VLLMURL) != len(cfg.VLLMModel) {
			return nil, fmt.Errorf("vllm-url and vllm-model have to be of same length")
		}
		client := vllm.New(cfg.VLLMURL, cfg.VLLMModel)

		proxy.RegisterGen(client)
		proxy.RegisterEmbeder(client)
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
	}

	if cfg.FireworksKey != "" {
		client := fireworks.New(cfg.FireworksKey)

		proxy.RegisterGen(client)
		proxy.RegisterEmbeder(client)
		logger.Info("Start", "action", "[gen] adding provider", "provider", client.Provider())
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
	}

	if cfg.XAiKey != "" {
		client := xai.New(cfg.XAiKey)

		proxy.RegisterGen(client)
		logger.Info("Start", "action", "[gen] adding provider", "provider", client.Provider())
	}

	if cfg.OMLXURL != "" {
		client := omlx.New(cfg.OMLXURL, cfg.OMLXKey)

		proxy.RegisterGen(client)
		proxy.RegisterEmbeder(client)
		logger.Info("Start", "action", "[gen] adding provider", "provider", client.Provider())
		logger.Info("Start", "action", "[embed] adding provider", "provider", client.Provider())
	}

	return proxy, nil
}
