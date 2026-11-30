package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/export"
)

func TestRunExport(t *testing.T) {
	cfg := fakeFACEITConfig(t, map[string]string{
		"/players/" + fixturePlayerID:                      "player.json",
		"/players/" + fixturePlayerID + "/stats/cs2":       "player_stats.json",
		"/players/" + fixturePlayerID + "/history":         "history.json",
		"/players/" + fixturePlayerID + "/games/cs2/stats": "player_match_stats_list.json",
	})
	dir := t.TempDir()
	lobbyPath := filepath.Join(dir, "lobby.json")
	if err := os.WriteFile(lobbyPath, []byte(`{"name":"Teste","players":[{"player_id":"`+fixturePlayerID+`","nickname":"sheriff"},{"player_id":"00000000-0000-0000-0000-00000000dead","nickname":"ninguem"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	if err := runExport(t.Context(), cfg, []string{"-lobby", lobbyPath, "-out", out}, logger, io.Discard); err != nil {
		t.Fatalf("runExport: %v\n%s", err, logs.String())
	}

	var lobby export.LobbyDoc
	readJSONFile(t, filepath.Join(out, "lobby.json"), &lobby)
	if lobby.Lobby.Name != "Teste" || len(lobby.Ranking) != 1 || lobby.Sample {
		t.Errorf("lobby = %+v", lobby)
	}
	if len(lobby.Missing) != 1 || lobby.Missing[0] != "ninguem" {
		t.Errorf("missing = %v", lobby.Missing)
	}

	var player export.PlayerDoc
	readJSONFile(t, filepath.Join(out, "players", "sheriff.json"), &player)
	// Só a partida "a" é de matchmaking no histórico; a "b" fica de fora.
	if player.Player.Elo != 1780 || len(player.Matches) != 1 || player.Matches[0].Map != "de_mirage" {
		t.Errorf("player = %+v, partidas = %+v", player.Player, player.Matches)
	}
	if m := player.Matches[0]; m.RoundsWon != 13 || m.RoundsLost != 9 || m.Kills != 24 {
		t.Errorf("partida = %+v", m)
	}

	state, err := export.LoadState(filepath.Join(out, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Elo[fixturePlayerID]) != 1 {
		t.Errorf("state.elo = %+v", state.Elo)
	}
	if !strings.Contains(logs.String(), "primeira execução") || !strings.Contains(logs.String(), "ninguem") {
		t.Errorf("logs sem os avisos esperados:\n%s", logs.String())
	}
	if strings.Contains(logs.String(), "test-key") {
		t.Error("a API key apareceu nos logs")
	}

	// Segunda execução a partir do state publicado.
	out2 := filepath.Join(dir, "out2")
	args := []string{"-lobby", lobbyPath, "-out", out2, "-state", filepath.Join(out, "state.json")}
	if err := runExport(t.Context(), cfg, args, logger, io.Discard); err != nil {
		t.Fatalf("segunda execução: %v", err)
	}
}

func TestRunExportUsage(t *testing.T) {
	cfg := fakeFACEITConfig(t, nil)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	tests := []struct {
		name string
		args []string
		key  string
		want string
	}{
		{name: "sem argumentos", args: nil, key: "test-key", want: "uso:"},
		{name: "flag desconhecida", args: []string{"-x"}, key: "test-key", want: "flag"},
		{name: "lobby inexistente", args: []string{"-lobby", "/nao/existe.json", "-out", t.TempDir()}, key: "test-key", want: "existe.json"},
		{name: "state inexistente", args: []string{"-lobby", "../../../../config/lobby.json", "-out", t.TempDir(), "-state", "/nao/state.json"}, key: "test-key", want: "state anterior"},
		{name: "sem key", args: []string{"-lobby", "../../../../config/lobby.json", "-out", t.TempDir()}, key: "", want: "FACEIT_API_KEY"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cfg
			c.APIKey = tt.key
			err := runExport(t.Context(), c, tt.args, logger, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("erro = %v, esperava conter %q", err, tt.want)
			}
		})
	}
}

func readJSONFile(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // ficheiro gerado pelo próprio teste
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
