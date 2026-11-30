package export

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/api"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/sheriff"
)

// -update regrava os ficheiros golden: go test ./internal/export -run Golden -update
var update = flag.Bool("update", false, "regravar os ficheiros golden em testdata/golden")

// Os JSON do site têm de cumprir os schemas LobbyData e PlayerData do
// contrato (contracts/openapi/go-stats-api.yaml), de onde o frontend gera os
// seus tipos.
func validateAgainstContract(t *testing.T, schemaName string, doc any) {
	t.Helper()
	spec, err := api.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	ref, ok := spec.Components.Schemas[schemaName]
	if !ok {
		t.Fatalf("o contrato não tem o schema %s", schemaName)
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if err := ref.Value.VisitJSON(v, openapi3.MultiErrors()); err != nil {
		t.Errorf("%s não cumpre o contrato:\n%v\n%s", schemaName, err, b)
	}
}

// goldenResult é uma execução determinística: semana com Sheriff coroado,
// jogador sem mínimo, partida de hub ignorada.
func goldenResult(t *testing.T) Result {
	t.Helper()
	src := fakeSource{players: map[string]fakePlayer{
		"NEYL": {elo: 2102, matches: []fakeMatch{
			{id: "m1", at: "2026-12-08T21:00:00Z", won: true, kills: 24, deaths: 12, mvps: 4},
			{id: "m2", at: "2026-12-09T21:00:00Z", won: false, kills: 15, deaths: 18, mvps: 1},
			{id: "hub", at: "2026-12-09T22:00:00Z", competition: "hub", won: true, kills: 40, deaths: 1},
			{id: "w1", at: "2026-12-02T21:00:00Z", won: true, kills: 20, deaths: 10, mvps: 3},
			{id: "w2", at: "2026-12-03T21:00:00Z", won: true, kills: 22, deaths: 11, mvps: 2},
		}},
		"kSHARK": {elo: 2900, matches: []fakeMatch{
			{id: "m1", at: "2026-12-08T21:00:00Z", won: true, kills: 30, deaths: 10, mvps: 5},
		}},
	}}
	prev := &State{
		Version:        StateVersion,
		LastClosedWeek: "2026-11-23",
		Sheriffs:       []SheriffDoc{},
		Elo:            map[string][]EloPoint{"id-NEYL": {{Date: "2026-12-06", Elo: 2050}}},
	}
	res, err := Run(t.Context(), src, lobbyOf("VILA REAL DINAMITOS", "NEYL", "kSHARK"), prev,
		mustTime(t, "2026-12-10T12:00:00Z"), sheriff.DefaultRules)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestOutputMatchesContract(t *testing.T) {
	res := goldenResult(t)
	validateAgainstContract(t, "LobbyData", res.Lobby)
	for name, doc := range res.Players {
		t.Run(name, func(t *testing.T) { validateAgainstContract(t, "PlayerData", doc) })
	}
}

// Os dados de exemplo do frontend também têm de cumprir o contrato.
func TestFrontendMocksMatchContract(t *testing.T) {
	mock := "../../../../frontend/public/mock"
	files := map[string]string{"lobby.json": "LobbyData"}
	players, err := filepath.Glob(filepath.Join(mock, "players", "*.json"))
	if err != nil || len(players) == 0 {
		t.Fatalf("sem perfis de exemplo em %s: %v", mock, err)
	}
	for _, p := range players {
		rel, _ := filepath.Rel(mock, p)
		files[rel] = "PlayerData"
	}
	for file, schema := range files {
		t.Run(file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(mock, file)) //nolint:gosec // ficheiros do repositório
			if err != nil {
				t.Fatal(err)
			}
			var v any
			if err := json.Unmarshal(b, &v); err != nil {
				t.Fatal(err)
			}
			validateAgainstContract(t, schema, v)
		})
	}
}

// Golden: o JSON gerado só muda quando se quer. Se a mudança for intencional,
// correr com -update e rever o diff.
func TestGoldenOutput(t *testing.T) {
	res := goldenResult(t)
	docs := map[string]any{"lobby.json": res.Lobby, "state.json": res.State}
	for name, doc := range res.Players {
		docs[filepath.Join("players", name)] = doc
	}
	for name, doc := range docs {
		t.Run(name, func(t *testing.T) {
			got, err := json.MarshalIndent(doc, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')
			path := filepath.Join("testdata", "golden", name)
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got, 0o600); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path) //nolint:gosec // ficheiro do repositório
			if err != nil {
				t.Fatalf("%v (correr com -update para criar)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s mudou; se for intencional, correr com -update e rever o diff.\n--- obtido ---\n%s", path, got)
			}
		})
	}
}
