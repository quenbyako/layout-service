package root

import (
	"log/slog"
	"net/url"

	"github.com/quenbyako/core"
	"github.com/quenbyako/core/contrib/params/grpc"
	"github.com/quenbyako/core/contrib/params/http"
)

type Config struct {
	core.UnimplementedActionConfig `env:"-"`

	CACerts      []string `env:"CA_CERTS"    default:""  envSeparator:","`
	VaultAddress *url.URL `env:"VAULT_ADDR"  default:""`

	LogLevel   slog.Level  `env:"YOURAPP_LOG_LEVEL"    default:"info"`
	GrpcPort   grpc.Server `env:"YOURAPP_GRPC_ADDR"    default:"grpc://0.0.0.0:5001"`
	HttpPort   http.Server `env:"YOURAPP_HTTP_ADDR"    default:"http://0.0.0.0:5002"`
	FileSecret *url.URL    `env:"YOURAPP_FILE_SECRETS" default:""`
	OtelHost   url.URL     `env:"YOURAPP_OTEL_HOST"    default:"grpc://127.0.0.1:4317"`
}

var _ core.ActionConfig = (*Config)(nil)

func (f Config) GetLogLevel() slog.Level    { return f.LogLevel }
func (f Config) GetCertPaths() []string     { return f.CACerts }
func (f Config) GetTraceEndpoint() *url.URL { return &f.OtelHost }
func (f Config) GetSecretDSNs() map[string]*url.URL {
	return map[string]*url.URL{
		"file":  f.FileSecret,
		"vault": f.VaultAddress,
	}
}
