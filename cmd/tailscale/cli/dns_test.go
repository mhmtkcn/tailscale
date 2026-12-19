// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package cli

import (
	"context"
	"strings"
	"testing"

	"tailscale.com/cmd/tailscale/tsdnsjsonv0"
)

func TestRunDNSQueryArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "no_args",
			args:    []string{},
			wantErr: "missing required argument: name",
		},
		{
			name:    "flag_after_name",
			args:    []string{"example.com", "--json"},
			wantErr: "unexpected flags after query name: --json",
		},
		{
			name:    "flag_after_name_and_type",
			args:    []string{"example.com", "AAAA", "--json"},
			wantErr: "unexpected flags after query name: --json",
		},
		{
			name:    "extra_args_after_type",
			args:    []string{"example.com", "AAAA", "extra"},
			wantErr: "unexpected extra arguments: extra",
		},
		{
			name:    "multiple_extra_args",
			args:    []string{"example.com", "AAAA", "extra1", "extra2"},
			wantErr: "unexpected extra arguments: extra1 extra2",
		},
		{
			name:    "non_flag_then_flag",
			args:    []string{"example.com", "AAAA", "foo", "--json"},
			wantErr: "unexpected flags after query name: --json",
		},
		{
			name:    "multiple_misplaced_flags",
			args:    []string{"example.com", "--json", "--verbose"},
			wantErr: "unexpected flags after query name: --json, --verbose",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runDNSQuery(context.Background(), tt.args)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestDNSStatusMagicDNSShadowedRoute(t *testing.T) {
	tests := []struct {
		name   string
		suffix string
		route  string
		active bool
		want   bool
	}{
		{"same suffix", "tailnet.ts.net", "tailnet.ts.net.", true, true},
		{"child", "tailnet.ts.net", "node.tailnet.ts.net", true, true},
		{"case and trailing dot", "Tailnet.TS.Net.", "Node.TAILNET.ts.net.", true, true},
		{"parent", "tailnet.ts.net", "ts.net.", true, false},
		{"lookalike", "tailnet.ts.net", "notailnet.ts.net", true, false},
		{"unrelated", "tailnet.ts.net", "example.com", true, false},
		{"root", "tailnet.ts.net", ".", true, false},
		{"disabled", "tailnet.ts.net", "node.tailnet.ts.net", false, false},
		{"missing suffix", "", "node.tailnet.ts.net", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &tsdnsjsonv0.StatusResponse{
				TailscaleDNS: true,
				CurrentTailnet: &tsdnsjsonv0.TailnetInfo{
					MagicDNSEnabled: tt.active,
					MagicDNSSuffix:  tt.suffix,
				},
				SplitDNSRoutes: map[string][]tsdnsjsonv0.ResolverInfo{
					tt.route: {{Addr: "100.1.2.3"}, {Addr: "100.1.2.4"}},
				},
			}
			out := formatDNSStatusText(data, false)
			warning := "Warning: MagicDNS takes precedence over this split DNS route (" + tt.route + ")."
			wantCount := 0
			if tt.want {
				wantCount = 1
			}
			if got := strings.Count(out, warning); got != wantCount {
				t.Errorf("warning count = %d, want warning = %v; output:\n%s", got, tt.want, out)
			}
		})
	}
}
