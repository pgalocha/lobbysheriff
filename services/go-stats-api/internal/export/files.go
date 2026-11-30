package export

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Lobby é o lobby fixo (config/lobby.json na raiz do repositório), até
// existir o php-players-api.
type Lobby struct {
	Name    string        `json:"name"`
	Players []LobbyPlayer `json:"players"`
}

// LobbyPlayer identifica um jogador pelo player_id da FACEIT, que não muda
// quando o jogador muda de nick. O nickname serve só para leitura humana (e
// para os avisos); o nick mostrado no site vem sempre da FACEIT.
// Para obter o player_id: go-stats-api faceit player <nick>.
type LobbyPlayer struct {
	PlayerID string `json:"player_id"`
	Nickname string `json:"nickname"`
}

// maxPlayers limita o lobby: cada jogador custa 4 pedidos à FACEIT por execução.
const maxPlayers = 50

// Validate verifica o nome e os jogadores (sem vazios nem player_id repetidos).
func (l Lobby) Validate() error {
	if strings.TrimSpace(l.Name) == "" {
		return errors.New("lobby sem nome")
	}
	if len(l.Players) == 0 || len(l.Players) > maxPlayers {
		return fmt.Errorf("o lobby tem de ter entre 1 e %d jogadores (tem %d)", maxPlayers, len(l.Players))
	}
	seen := map[string]bool{}
	for _, p := range l.Players {
		id := strings.TrimSpace(p.PlayerID)
		if id == "" || strings.TrimSpace(p.Nickname) == "" {
			return fmt.Errorf("jogador sem player_id ou nickname no lobby: %+v", p)
		}
		if seen[id] {
			return fmt.Errorf("player_id repetido no lobby: %s (%s)", id, p.Nickname)
		}
		seen[id] = true
	}
	return nil
}

// LoadLobby lê e valida o ficheiro do lobby.
func LoadLobby(path string) (Lobby, error) {
	var l Lobby
	if err := readJSON(path, &l); err != nil {
		return Lobby{}, err
	}
	if err := l.Validate(); err != nil {
		return Lobby{}, fmt.Errorf("%s: %w", path, err)
	}
	return l, nil
}

// LoadState lê o state.json da execução anterior.
func LoadState(path string) (*State, error) {
	var s State
	if err := readJSON(path, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path) //nolint:gosec // caminho vem da linha de comandos
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Write grava lobby.json, players/*.json e state.json em dir.
func Write(dir string, r Result) error {
	if err := os.MkdirAll(filepath.Join(dir, "players"), 0o755); err != nil { //nolint:gosec // ficheiros públicos do site

		return err
	}
	if err := writeJSON(filepath.Join(dir, "lobby.json"), r.Lobby); err != nil {
		return err
	}
	for name, doc := range r.Players {
		if err := writeJSON(filepath.Join(dir, "players", name), doc); err != nil {
			return err
		}
	}
	return writeJSON(filepath.Join(dir, "state.json"), r.State)
}

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return os.WriteFile(path, append(b, '\n'), 0o644) //nolint:gosec // ficheiros públicos do site
}
