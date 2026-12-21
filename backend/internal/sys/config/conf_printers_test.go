package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrintersConfValidate(t *testing.T) {
	valid := PrintersConf{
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
		name    string
		config  PrintersConf
		wantErr bool
	}{
		{"empty config", PrintersConf{}, false},
		{"valid config", valid, false},
		{"missing default", PrintersConf{
			Hosts: valid.Hosts,
			Ports: valid.Ports,
		}, true},
		{"unknown default", PrintersConf{
			Default: "unknown",
			Hosts:   valid.Hosts,
			Ports:   valid.Ports,
		}, true},
		{"missing port", PrintersConf{
			Default: "raspberry",
			Hosts:   valid.Hosts,
			Ports: map[string]int{
				"raspberry": 1631,
			},
		}, true},
		{"invalid port", PrintersConf{
			Default: "raspberry",
			Hosts:   map[string]string{"raspberry": "dymo-gateway"},
			Ports:   map[string]int{"raspberry": 70000},
		}, true},
		{"invalid host", PrintersConf{
			Default: "raspberry",
			Hosts:   map[string]string{"raspberry": "invalid/host"},
			Ports:   map[string]int{"raspberry": 1631},
		}, true},
		{"unknown rule printer", PrintersConf{
			Default: "raspberry",
			Hosts:   valid.Hosts,
			Ports:   valid.Ports,
			Rules: map[string]string{
				"stampa-orange": "unknown",
			},
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestNewLoadsPrintersFromEnvironment(t *testing.T) {
	t.Setenv("HBOX_PRINTERS_DEFAULT", "raspberry")
	t.Setenv("HBOX_PRINTERS_HOSTS", "raspberry:dymo-gateway;orange:dymo-gateway")
	t.Setenv("HBOX_PRINTERS_PORTS", "raspberry:1631;orange:1632")
	t.Setenv("HBOX_PRINTERS_RULES", "stampa-orange:orange")

	cfg, err := New("test", "printer configuration test")
	require.NoError(t, err)

	require.Equal(t, "raspberry", cfg.Printers.Default)
	require.Equal(t, "dymo-gateway", cfg.Printers.Hosts["raspberry"])
	require.Equal(t, "dymo-gateway", cfg.Printers.Hosts["orange"])
	require.Equal(t, 1631, cfg.Printers.Ports["raspberry"])
	require.Equal(t, 1632, cfg.Printers.Ports["orange"])
	require.Equal(t, "orange", cfg.Printers.Rules["stampa-orange"])
}
