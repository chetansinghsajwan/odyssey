// Package config reads the server's settings from the environment, so the same binary runs
// locally and on Cloud Run.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/chetansinghsajwan/odyssey/backend/internal/logging"
)

// Config holds the settings the server needs to start.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port int

	// DatabaseURL is the connection string of the Postgres database, for example
	// postgres://user:password@host:5432/odyssey?sslmode=require.
	DatabaseURL string

	// ReceiptsDir is the directory on local disk where receipt files are kept, when ObjectStorage is nil.
	ReceiptsDir string

	// ObjectStorage says where receipt files are kept instead of the disk, or is nil when
	// RECEIPTS_BUCKET is not set.
	ObjectStorage *ObjectStorage

	// PoolMaxConns is the most connections the database pool opens.
	PoolMaxConns int32

	// CORSOrigins are the origins whose browser pages may call the API: the Tauri app origins and
	// the ones listed in CORS_ORIGINS.
	CORSOrigins []string

	// TrustedProxy is true when the server runs behind a proxy that sets X-Forwarded-For, so the
	// client address comes from that header and not from the connection.
	TrustedProxy bool

	// PublicBaseURL is the address the API is reachable at from outside, without a trailing slash.
	// Social sign-in providers call back to it. It is empty when no provider is configured.
	PublicBaseURL string

	// AuthRedirectURIs are the client addresses a social sign-in may return to, matched exactly:
	// the web app's page and the apps' deep links (AUTH_REDIRECT_URIS).
	AuthRedirectURIs []string

	// Google is the Google sign-in client, or nil when GOOGLE_CLIENT_ID is not set.
	Google *OAuthClient

	// LogLevel is the lowest level the server logs. Debug adds an entry for every request.
	LogLevel slog.Level

	// LogFormat is how a log entry is written: JSON for a log service, text for a terminal.
	LogFormat logging.Format
}

// OAuthClient is this server's registration at a social sign-in provider.
type OAuthClient struct {
	// ClientID is the provider's ID of this server.
	ClientID string

	// ClientSecret is the secret that proves the server is that client.
	ClientSecret string
}

// ObjectStorage holds the settings of an S3-compatible bucket, such as Neon object storage. The
// variable names are the ones `neon env pull` writes.
type ObjectStorage struct {
	// Bucket is the bucket that holds the receipts (RECEIPTS_BUCKET).
	Bucket string

	// Endpoint is the service's URL (AWS_ENDPOINT_URL_S3).
	Endpoint string

	// Region is the service's region (AWS_REGION).
	Region string

	// AccessKeyID is the bucket credential's ID (AWS_ACCESS_KEY_ID).
	AccessKeyID string

	// SecretAccessKey is the bucket credential's secret (AWS_SECRET_ACCESS_KEY).
	SecretAccessKey string
}

// tauriOrigins are the origins the Tauri app's web view calls from, on each platform. They are
// always allowed.
var tauriOrigins = []string{"tauri://localhost", "http://tauri.localhost", "https://tauri.localhost"}

// defaultReceiptsDir is where receipts go when RECEIPTS_DIR is not set. It is under .dev, which
// git ignores, so a local run never commits a receipt.
const defaultReceiptsDir = ".dev/receipts"

// Load reads the settings from the environment. It fails when a setting is missing or invalid,
// because the server must not start on a guessed value.
func Load() (Config, error) {
	rawPort := os.Getenv("PORT")
	if rawPort == "" {
		return Config{}, fmt.Errorf("PORT is not set: set it to the port the server should listen on")
	}

	port, err := strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT is %q: it must be a number from 1 to 65535", rawPort)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is not set: set it to the Postgres connection string")
	}

	receiptsDir := os.Getenv("RECEIPTS_DIR")
	if receiptsDir == "" {
		receiptsDir = defaultReceiptsDir
	}

	objectStorage, err := loadObjectStorage()
	if err != nil {
		return Config{}, err
	}

	poolMaxConns, err := loadPoolMaxConns()
	if err != nil {
		return Config{}, err
	}

	corsOrigins, err := loadCORSOrigins()
	if err != nil {
		return Config{}, err
	}

	trustedProxy := false

	rawTrustedProxy := os.Getenv("TRUSTED_PROXY")
	if rawTrustedProxy != "" {
		trustedProxy, err = strconv.ParseBool(rawTrustedProxy)
		if err != nil {
			return Config{}, fmt.Errorf("TRUSTED_PROXY is %q: it must be true or false", rawTrustedProxy)
		}
	}

	social, err := loadSocialSignIn()
	if err != nil {
		return Config{}, err
	}

	logLevel, err := loadLogLevel()
	if err != nil {
		return Config{}, err
	}

	logFormat, err := logging.ParseFormat(os.Getenv("LOG_FORMAT"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:          port,
		DatabaseURL:   databaseURL,
		ReceiptsDir:   receiptsDir,
		ObjectStorage: objectStorage,
		PoolMaxConns:  poolMaxConns,
		CORSOrigins:   corsOrigins,
		TrustedProxy:  trustedProxy,
		LogLevel:      logLevel,
		LogFormat:     logFormat,

		PublicBaseURL:    social.publicBaseURL,
		AuthRedirectURIs: social.redirectURIs,
		Google:           social.google,
	}, nil
}

// loadObjectStorage reads the object storage settings. It returns nil when RECEIPTS_BUCKET is not
// set, and fails when it is set but a setting it needs is missing.
func loadObjectStorage() (*ObjectStorage, error) {
	bucket := os.Getenv("RECEIPTS_BUCKET")
	if bucket == "" {
		return nil, nil //nolint:nilnil // nil means the disk store is used.
	}

	storage := &ObjectStorage{
		Bucket:          bucket,
		Endpoint:        os.Getenv("AWS_ENDPOINT_URL_S3"),
		Region:          os.Getenv("AWS_REGION"),
		AccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
	}

	for name, value := range map[string]string{
		"AWS_ENDPOINT_URL_S3":   storage.Endpoint,
		"AWS_REGION":            storage.Region,
		"AWS_ACCESS_KEY_ID":     storage.AccessKeyID,
		"AWS_SECRET_ACCESS_KEY": storage.SecretAccessKey,
	} {
		if value == "" {
			return nil, fmt.Errorf("%s is not set: it is needed because RECEIPTS_BUCKET is set", name)
		}
	}

	return storage, nil
}

// loadLogLevel reads LOG_LEVEL, which is debug, info, warn or error and defaults to info.
func loadLogLevel() (slog.Level, error) {
	raw := os.Getenv("LOG_LEVEL")
	if raw == "" {
		return slog.LevelInfo, nil
	}

	var level slog.Level

	err := level.UnmarshalText([]byte(raw))
	if err != nil {
		return 0, fmt.Errorf("LOG_LEVEL is %q: it must be debug, info, warn or error", raw)
	}

	return level, nil
}

// loadPoolMaxConns reads POOL_MAX_CONNS, which defaults to twice the CPU count and at least 10.
func loadPoolMaxConns() (int32, error) {
	raw := os.Getenv("POOL_MAX_CONNS")
	if raw == "" {
		return int32(max(10, 2*runtime.NumCPU())), nil
	}

	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("POOL_MAX_CONNS is %q: it must be a whole number of at least 1", raw)
	}

	return int32(value), nil
}

// loadCORSOrigins returns the Tauri origins plus the comma-separated origins in CORS_ORIGINS. A
// wildcard is refused, because the API must only answer origins it was told about.
func loadCORSOrigins() ([]string, error) {
	origins := append([]string(nil), tauriOrigins...)

	for origin := range strings.SplitSeq(os.Getenv("CORS_ORIGINS"), ",") {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin == "" {
			continue
		}

		if strings.Contains(origin, "*") {
			return nil, fmt.Errorf("CORS_ORIGINS has %q: list each origin, a wildcard is not allowed", origin)
		}

		origins = append(origins, origin)
	}

	return origins, nil
}

// socialSignIn holds the settings of the social sign-in providers.
type socialSignIn struct {
	publicBaseURL string
	redirectURIs  []string
	google        *OAuthClient
}

// loadSocialSignIn reads the social sign-in settings. A provider is on when its client ID is set,
// and then its secret, PUBLIC_BASE_URL and AUTH_REDIRECT_URIS must be set too.
func loadSocialSignIn() (socialSignIn, error) {
	var social socialSignIn

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	if clientID == "" {
		return social, nil
	}

	social.google = &OAuthClient{ClientID: clientID, ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET")}
	social.publicBaseURL = strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")

	for uri := range strings.SplitSeq(os.Getenv("AUTH_REDIRECT_URIS"), ",") {
		uri = strings.TrimSpace(uri)
		if uri != "" {
			social.redirectURIs = append(social.redirectURIs, uri)
		}
	}

	for name, value := range map[string]string{
		"GOOGLE_CLIENT_SECRET": social.google.ClientSecret,
		"PUBLIC_BASE_URL":      social.publicBaseURL,
	} {
		if value == "" {
			return socialSignIn{}, fmt.Errorf("%s is not set: it is needed because GOOGLE_CLIENT_ID is set", name)
		}
	}

	if len(social.redirectURIs) == 0 {
		return socialSignIn{}, fmt.Errorf("AUTH_REDIRECT_URIS is not set: list the client addresses a sign-in may return to")
	}

	return social, nil
}
