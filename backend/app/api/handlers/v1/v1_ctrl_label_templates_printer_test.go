package v1

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/config"
)

func TestResolvePrinter(t *testing.T) {
	cfg := &config.Config{}
	cfg.Printers = config.PrintersConf{
		Default: "raspberry",
		Hosts: map[string]string{
			"raspberry": "dymo-gateway",
			"orange":    "dymo-gateway",
		},
		Ports: map[string]int{
			"raspberry": 1631,
			"orange":    1632,
		},
		Rules: map[string]string{
			"stampa-orange": "orange",
		},
	}

	tests := []struct {
		name     string
		manual   string
		tags     []string
		wantHost string
		wantPort int
		wantErr  bool
	}{
		{
			name:     "manual printer overrides tag rule",
			manual:   "raspberry",
			tags:     []string{"stampa-orange"},
			wantHost: "dymo-gateway",
			wantPort: 1631,
		},
		{
			name:     "automatic tag rule",
			tags:     []string{"stampa-orange"},
			wantHost: "dymo-gateway",
			wantPort: 1632,
		},
		{
			name:     "default printer",
			tags:     []string{"altro-tag"},
			wantHost: "dymo-gateway",
			wantPort: 1631,
		},
		{
			name:    "unknown manual printer",
			manual:  "inesistente",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, port, err := resolvePrinter(cfg, tt.manual, tt.tags)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.wantHost, host)
			require.Equal(t, tt.wantPort, port)
		})
	}
}
