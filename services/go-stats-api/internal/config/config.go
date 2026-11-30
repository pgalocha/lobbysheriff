// Package config carrega a configuração do serviço a partir de variáveis de ambiente.
package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config é a configuração do go-stats-api.
type Config struct {
	Env  string
	Port int
	// Origens autorizadas a chamar a API a partir do browser (CORS), ex.: o
	// Swagger UI local. Vazio = CORS desativado (em staging/produção o
	// frontend e a API partilham a origem através do gateway).
	CORSAllowedOrigins []string
	MySQL              MySQL
	Redis              Redis
	FACEIT             FACEIT
}

// FACEIT é o acesso à FACEIT Data API v4.
//
// A APIKey não é exigida pelo Load: só os subcomandos faceit e export falam
// com a FACEIT, e chamam Validate. (O servidor está dormente e ainda não a usa.)
type FACEIT struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
	// RateLimit: pedidos por segundo à FACEIT (a key permite 20/s e é
	// partilhada por todos os ambientes, por isso o valor por omissão é 10).
	RateLimit int
	// MaxRetries: novas tentativas (backoff exponencial) em 429, 5xx e erros
	// de rede. 0 desativa.
	MaxRetries int
}

// Validate falha se faltar algo necessário para chamar a FACEIT.
func (f FACEIT) Validate() error {
	if f.APIKey == "" {
		return errors.New("FACEIT_API_KEY é obrigatória")
	}
	return nil
}

// MySQL é a ligação ao schema do go-stats-api.
type MySQL struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
}

// Addr devolve host:porta do MySQL.
func (m MySQL) Addr() string {
	return net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
}

// Redis é a ligação ao Redis.
type Redis struct {
	Host     string
	Port     int
	Password string
}

// Addr devolve host:porta do Redis.
func (r Redis) Addr() string {
	return net.JoinHostPort(r.Host, strconv.Itoa(r.Port))
}

// Load lê a configuração do ambiente, aplicando valores por omissão.
// Devolve todos os erros de uma vez, para não ser preciso corrigir um a um.
func Load() (Config, error) {
	var errs []error
	l := loader{errs: &errs}

	cfg := Config{
		Env:                l.string("APP_ENV", "local"),
		Port:               l.port("GO_STATS_API_PORT", 8080),
		CORSAllowedOrigins: l.list("CORS_ALLOWED_ORIGINS"),
		MySQL: MySQL{
			Host:     l.string("MYSQL_HOST", "mysql"),
			Port:     l.port("MYSQL_PORT", 3306),
			Database: l.required("STATS_DB_NAME"),
			User:     l.required("STATS_DB_USER"),
			Password: l.required("STATS_DB_PASSWORD"),
		},
		Redis: Redis{
			Host:     l.string("REDIS_HOST", "redis"),
			Port:     l.port("REDIS_PORT", 6379),
			Password: l.string("REDIS_PASSWORD", ""),
		},
		FACEIT: l.faceit(),
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// LoadFACEIT lê só a configuração da FACEIT. Usado pelos subcomandos que não
// tocam no MySQL nem no Redis (faceit, export), por exemplo no GitHub Actions.
func LoadFACEIT() (FACEIT, error) {
	var errs []error
	f := loader{errs: &errs}.faceit()
	if err := errors.Join(errs...); err != nil {
		return FACEIT{}, err
	}
	return f, nil
}

func (l loader) faceit() FACEIT {
	return FACEIT{
		APIKey:     l.string("FACEIT_API_KEY", ""),
		BaseURL:    l.string("FACEIT_API_BASE_URL", "https://open.faceit.com/data/v4"),
		Timeout:    l.duration("FACEIT_HTTP_TIMEOUT", 10*time.Second),
		RateLimit:  l.intRange("FACEIT_RATE_LIMIT", 10, 1, 20),
		MaxRetries: l.intRange("FACEIT_MAX_RETRIES", 3, 0, 10),
	}
}

// Addr devolve o endereço onde o servidor HTTP escuta.
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

type loader struct {
	errs *[]error
}

func (l loader) string(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// list lê uma lista separada por vírgulas, ignorando entradas vazias.
func (l loader) list(key string) []string {
	var out []string
	for _, v := range strings.Split(os.Getenv(key), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func (l loader) required(key string) string {
	v := os.Getenv(key)
	if v == "" {
		*l.errs = append(*l.errs, fmt.Errorf("%s é obrigatória", key))
	}
	return v
}

func (l loader) port(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*l.errs = append(*l.errs, fmt.Errorf("%s inválida %q: %w", key, v, err))
		return 0
	}
	if n < 1 || n > 65535 {
		*l.errs = append(*l.errs, fmt.Errorf("%s fora do intervalo 1-65535: %d", key, n))
		return 0
	}
	return n
}

// duration lê uma duração no formato do Go (ex.: 10s, 1m30s); tem de ser positiva.
func (l loader) duration(key string, fallback time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		*l.errs = append(*l.errs, fmt.Errorf("%s inválida %q: %w", key, v, err))
		return 0
	}
	if d <= 0 {
		*l.errs = append(*l.errs, fmt.Errorf("%s tem de ser positiva: %s", key, d))
		return 0
	}
	return d
}

// intRange lê um inteiro entre min e max (inclusive).
func (l loader) intRange(key string, fallback, minV, maxV int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*l.errs = append(*l.errs, fmt.Errorf("%s inválida %q: %w", key, v, err))
		return 0
	}
	if n < minV || n > maxV {
		*l.errs = append(*l.errs, fmt.Errorf("%s fora do intervalo %d-%d: %d", key, minV, maxV, n))
		return 0
	}
	return n
}
