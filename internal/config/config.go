package config

import (
	"fmt"
	"os"
	"time"

	"github.com/bit-issues/backend/internal/commitref"
	"github.com/go-core-fx/config"
)

type http struct {
	Address     string   `koanf:"address"`
	ProxyHeader string   `koanf:"proxy_header"`
	Proxies     []string `koanf:"proxies"`

	OpenAPI openAPIConfig `koanf:"openapi"`
}

type openAPIConfig struct {
	Enabled    bool   `koanf:"enabled"`
	PublicHost string `koanf:"public_host"`
	PublicPath string `koanf:"public_path"`
}

type httpClientConfig struct {
	Timeout time.Duration `koanf:"timeout"`
}

type databaseConfig struct {
	URL             string        `koanf:"url"`
	ConnMaxIdleTime time.Duration `koanf:"conn_max_idle_time"`
	ConnMaxLifetime time.Duration `koanf:"conn_max_lifetime"`
	MaxOpenConns    int           `koanf:"max_open_conns"`
	MaxIdleConns    int           `koanf:"max_idle_conns"`
}

type jwtConfig struct {
	Secret     string        `koanf:"secret"`
	AccessTTL  time.Duration `koanf:"access_ttl"`
	RefreshTTL time.Duration `koanf:"refresh_ttl"`
	Issuer     string        `koanf:"issuer"`
	ReuseGrace time.Duration `koanf:"reuse_grace"`
}

type storageConfig struct {
	URL      string        `koanf:"url"`
	LinksTTL time.Duration `koanf:"links_ttl"`
}

type attachmentsConfig struct {
	MaxSize uint64 `koanf:"max_size"`
}

type webauthnConfig struct {
	RPDisplayName string   `koanf:"rp_display_name"`
	RPID          string   `koanf:"rp_id"`
	RPOrigins     []string `koanf:"rp_origins"`
}

type cacheConfig struct {
	URL string `koanf:"url"`
}

type webhooksConfig struct {
	Secret       string `koanf:"secret"`
	BotUserEmail string `koanf:"bot_user_email"`
}

type commitrefConfig struct {
	ActionKeywords map[string]commitref.KeywordEntry `koanf:"action_keywords"`
}

type oauthConfig struct {
	ClientID           string `koanf:"client_id"`
	ClientSecret       string `koanf:"client_secret"`
	TokenEncryptionKey string `koanf:"token_encryption_key"`
}

type bitbucketConfig struct {
	CallbackURL string `koanf:"callback_url"`
}

type eventsConfig struct {
	HeartbeatInterval time.Duration `koanf:"heartbeat_interval"`
}

type Config struct {
	HTTP        http              `koanf:"http"`
	HTTPClient  httpClientConfig  `koanf:"http_client"`
	Database    databaseConfig    `koanf:"database"`
	JWT         jwtConfig         `koanf:"jwt"`
	Storage     storageConfig     `koanf:"storage"`
	Attachments attachmentsConfig `koanf:"attachments"`
	WebAuthn    webauthnConfig    `koanf:"webauthn"`
	Cache       cacheConfig       `koanf:"cache"`
	Webhooks    webhooksConfig    `koanf:"webhooks"`
	Commitref   commitrefConfig   `koanf:"commitref"`
	OAuth       oauthConfig       `koanf:"oauth"`
	Bitbucket   bitbucketConfig   `koanf:"bitbucket"`
	Events      eventsConfig      `koanf:"events"`
}

func Default() Config {
	//nolint:gosec,mnd,goconst // default values
	return Config{
		HTTP: http{
			Address:     "127.0.0.1:3000",
			ProxyHeader: "X-Forwarded-For",
			Proxies:     []string{},
			OpenAPI: openAPIConfig{
				Enabled:    true,
				PublicHost: "",
				PublicPath: "",
			},
		},
		HTTPClient: httpClientConfig{
			Timeout: 30 * time.Second,
		},
		Database: databaseConfig{
			URL:             "mariadb://bit-issues:bit-issues@127.0.0.1:3306/bit-issues?charset=utf8mb4&parseTime=True&loc=UTC&clientFoundRows=true",
			ConnMaxIdleTime: 0,
			ConnMaxLifetime: 0,
			MaxOpenConns:    0,
			MaxIdleConns:    0,
		},
		JWT: jwtConfig{
			Secret:     "secret",
			AccessTTL:  time.Minute * 15,
			RefreshTTL: 7 * 24 * time.Hour,
			Issuer:     "bitissues.dev",
			ReuseGrace: 30 * time.Second,
		},
		Storage: storageConfig{
			URL:      "s3://storage.bitissues.dev/attachments?endpoint=storage.bitissues.dev&region=us-east-1",
			LinksTTL: time.Minute * 15,
		},
		Attachments: attachmentsConfig{
			MaxSize: 10 * 1024 * 1024,
		},
		WebAuthn: webauthnConfig{
			RPDisplayName: "BitIssues",
			RPID:          "localhost",
			RPOrigins:     []string{"http://localhost:5173"},
		},
		Cache: cacheConfig{
			URL: "memory://",
		},
		Webhooks: webhooksConfig{
			Secret:       "",
			BotUserEmail: "bot@bitissues.local",
		},
		Commitref: commitrefConfig{
			ActionKeywords: map[string]commitref.KeywordEntry{
				"fixes":    {Status: "Resolved", Verb: "Resolved"},
				"fixed":    {Status: "Resolved", Verb: "Resolved"},
				"fix":      {Status: "Resolved", Verb: "Resolved"},
				"resolves": {Status: "Resolved", Verb: "Resolved"},
				"resolved": {Status: "Resolved", Verb: "Resolved"},
				"resolve":  {Status: "Resolved", Verb: "Resolved"},
				"closes":   {Status: "Closed", Verb: "Closed"},
				"closed":   {Status: "Closed", Verb: "Closed"},
				"close":    {Status: "Closed", Verb: "Closed"},
				"blocks":   {Status: "On Hold", Verb: "On Hold"},
				"blocked":  {Status: "On Hold", Verb: "On Hold"},
				"block":    {Status: "On Hold", Verb: "On Hold"},
				"on hold":  {Status: "On Hold", Verb: "On Hold"},
			},
		},
		OAuth: oauthConfig{
			ClientID:           "",
			ClientSecret:       "",
			TokenEncryptionKey: "",
		},
		Bitbucket: bitbucketConfig{
			CallbackURL: "",
		},
		Events: eventsConfig{
			HeartbeatInterval: 15 * time.Second,
		},
	}
}

func New() (Config, error) {
	cfg := Default()

	options := []config.Option{}
	if yamlPath := os.Getenv("CONFIG_PATH"); yamlPath != "" {
		options = append(options, config.WithLocalYAML(yamlPath))
	}

	if err := config.Load(&cfg, options...); err != nil {
		return Config{}, fmt.Errorf("failed to load config: %w", err)
	}

	return cfg, nil
}
