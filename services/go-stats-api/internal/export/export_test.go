package export

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/faceit"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/sheriff"
)

// ─── FACEIT falsa ───────────────────────────────────────────────────────────

type fakeMatch struct {
	id          string
	at          string // RFC 3339
	competition string // "" = matchmaking
	bestOf      string // "" = "1"
	won         bool
	kills       int
	deaths      int
	mvps        int
}

type fakePlayer struct {
	elo     int
	matches []fakeMatch
}

type fakeSource struct {
	players map[string]fakePlayer
	err     error // devolvido por GetPlayerStats (simula a FACEIT em baixo)
}

// lobbyOf monta um lobby com player_id = "id-<nick>".
func lobbyOf(name string, nicks ...string) Lobby {
	l := Lobby{Name: name}
	for _, n := range nicks {
		l.Players = append(l.Players, LobbyPlayer{PlayerID: "id-" + n, Nickname: n})
	}
	return l
}

func (f fakeSource) GetPlayer(_ context.Context, id string) (faceit.Player, error) {
	nick := strings.TrimPrefix(id, "id-")
	p, ok := f.players[nick]
	if !ok {
		return faceit.Player{}, &faceit.APIError{StatusCode: 404}
	}
	return faceit.Player{
		PlayerID:  "id-" + nick,
		Nickname:  nick,
		Country:   "pt",
		FaceitURL: "https://www.faceit.com/{lang}/players/" + nick,
		Games:     map[string]faceit.PlayerGame{faceit.GameCS2: {Region: "EU", SkillLevel: 8, FaceitElo: p.elo}},
	}, nil
}

func (f fakeSource) GetPlayerStats(context.Context, string, string) (faceit.PlayerStats, error) {
	if f.err != nil {
		return faceit.PlayerStats{}, f.err
	}
	return faceit.PlayerStats{
		Lifetime: map[string]any{
			"Matches": "412", "Win Rate %": "53", "Average K/D Ratio": "1.12", "K/D Ratio": "461.44",
			"ADR": "79.3", "Average Headshots %": "48",
		},
		Segments: []faceit.StatsSegment{{Label: "Mirage", Type: "Map", Mode: "5v5", ImgSmall: "https://img.test/mirage.jpg"}},
	}, nil
}

// page devolve os índices [offset, offset+limit) de n elementos.
func page(n, offset, limit int) (int, int) {
	return min(offset, n), min(offset+limit, n)
}

func (f fakeSource) GetPlayerHistory(_ context.Context, id string, o faceit.HistoryOptions) (faceit.MatchHistory, error) {
	var h faceit.MatchHistory
	ms := f.players[strings.TrimPrefix(id, "id-")].matches
	from, to := page(len(ms), o.Offset, o.Limit)
	for _, m := range ms[from:to] {
		comp := m.competition
		if comp == "" {
			comp = "matchmaking"
		}
		at, _ := time.Parse(time.RFC3339, m.at)
		h.Items = append(h.Items, faceit.MatchSummary{
			MatchID: m.id, CompetitionType: comp, Status: "finished", FinishedAt: at.Unix(),
			FaceitURL: "https://www.faceit.com/{lang}/cs2/room/" + m.id,
		})
	}
	return h, nil
}

func (f fakeSource) GetPlayerMatchStats(_ context.Context, id, _ string, o faceit.MatchStatsOptions) (faceit.PlayerMatchStatsList, error) {
	var l faceit.PlayerMatchStatsList
	ms := f.players[strings.TrimPrefix(id, "id-")].matches
	from, to := page(len(ms), o.Offset, o.Limit)
	for _, m := range ms[from:to] {
		at, err := time.Parse(time.RFC3339, m.at)
		if err != nil {
			return l, err
		}
		bo, result, final := m.bestOf, "0", "9"
		if bo == "" {
			bo = "1"
		}
		if m.won {
			result, final = "1", "13"
		}
		l.Items = append(l.Items, faceit.PlayerMatchStats{Stats: faceit.StatValues{
			"Match Id": m.id, "Best Of": bo, "Map": "de_mirage", "Result": result,
			"Final Score": final, "Rounds": "22", "Score": "13 / 9",
			"Kills": strconv.Itoa(m.kills), "Deaths": strconv.Itoa(m.deaths), "Assists": "3",
			"Headshots": strconv.Itoa(m.kills / 2), "MVPs": strconv.Itoa(m.mvps), "ADR": "80.5",
			"Double Kills": strconv.Itoa(m.kills / 10), "Triple Kills": "0", "Quadro Kills": "0", "Penta Kills": "0",
			"Match Finished At": strconv.FormatInt(at.UnixMilli(), 10),
		}})
	}
	return l, nil
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// ─── Testes ─────────────────────────────────────────────────────────────────

func TestRunFirstExecution(t *testing.T) {
	src := fakeSource{players: map[string]fakePlayer{
		"NEYL": {elo: 1780, matches: []fakeMatch{
			{id: "m1", at: "2026-12-01T21:00:00Z", won: true, kills: 25, deaths: 10, mvps: 4},
			{id: "m2", at: "2026-12-01T22:00:00Z", won: true, kills: 20, deaths: 15, mvps: 2},
			{id: "hub", at: "2026-12-01T23:00:00Z", competition: "hub", won: true, kills: 40, deaths: 1},
			{id: "bo3", at: "2026-12-01T23:30:00Z", bestOf: "3", won: true, kills: 40, deaths: 1},
			{id: "old", at: "2026-11-20T21:00:00Z", won: false, kills: 5, deaths: 20},
		}},
		"kSHARK": {elo: 2100, matches: []fakeMatch{
			{id: "m1", at: "2026-12-01T21:00:00Z", won: true, kills: 30, deaths: 10, mvps: 5},
		}},
		"zorgmc": {elo: 1500},
	}}
	lobby := lobbyOf("VILA REAL DINAMITOS", "NEYL", "kSHARK", "zorgmc", "sumiu")
	now := mustTime(t, "2026-12-02T12:00:00Z") // quarta-feira

	res, err := Run(t.Context(), src, lobby, nil, now, sheriff.DefaultRules)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	// Primeira execução: galeria vazia, semana anterior dada como fechada.
	if res.State.LastClosedWeek != "2026-11-23" || len(res.State.Sheriffs) != 0 {
		t.Errorf("state = %+v", res.State)
	}
	if got := res.Lobby.Missing; len(got) != 1 || got[0] != "sumiu" {
		t.Errorf("missing = %v", got)
	}
	if len(res.Warnings) == 0 {
		t.Error("esperava aviso para o nick inexistente")
	}

	w := res.Lobby.Week
	if w.Start != "2026-11-30" || w.End != "2026-12-06" || w.CrowningAt != "2026-12-06T23:59:00Z" {
		t.Errorf("week = %+v", w)
	}
	if w.Matches != 2 { // m1 (partilhada) e m2; hub e BO3 não contam
		t.Errorf("partidas da semana = %d, esperava 2", w.Matches)
	}

	r := res.Lobby.Ranking
	if len(r) != 3 || r[0].Nickname != "NEYL" || r[0].Score == nil || r[0].Matches != 2 {
		t.Fatalf("ranking = %+v", r)
	}
	if r[1].Nickname != "kSHARK" || r[1].Score != nil {
		t.Errorf("kSHARK tem 1 partida e não devia pontuar: %+v", r[1])
	}

	if len(res.Players) != 3 {
		t.Fatalf("perfis = %d, esperava 3 (um por jogador encontrado)", len(res.Players))
	}
	neyl, ok := res.Players["neyl.json"]
	if !ok {
		t.Fatalf("falta neyl.json: %v", res.Players)
	}
	if neyl.Player.Elo != 1780 || neyl.Player.FaceitURL != "https://www.faceit.com/en/players/NEYL" {
		t.Errorf("player = %+v", neyl.Player)
	}
	if neyl.Lobby.Position == nil || *neyl.Lobby.Position != 1 || neyl.Lobby.Players != 4 {
		t.Errorf("lobby = %+v", neyl.Lobby)
	}
	if len(neyl.Matches) != 3 || neyl.Matches[0].MatchID != "m2" {
		t.Errorf("partidas = %+v (esperava m2, m1, old; sem hub nem BO3)", neyl.Matches)
	}
	if m := neyl.Matches[0]; m.RoundsWon != 13 || m.RoundsLost != 9 || m.KDRatio != 1.33 {
		t.Errorf("partida = %+v", m)
	}
	if neyl.Lifetime.KDRatio != 1.12 || neyl.Lifetime.Matches != 412 || neyl.Lifetime.MVPsPerMatch != nil {
		t.Errorf("lifetime = %+v (usa as chaves Average e não tem MVPs)", neyl.Lifetime)
	}
	if len(neyl.Week.Breakdown) != 5 || neyl.Week.Breakdown[0].PctOfBest != 100 {
		t.Errorf("breakdown = %+v", neyl.Week.Breakdown)
	}
	if got := res.State.Elo["id-NEYL"]; len(got) != 1 || got[0] != (EloPoint{Date: "2026-12-02", Elo: 1780}) {
		t.Errorf("elo = %+v", got)
	}
	zorg := res.Players["zorgmc.json"]
	if zorg.Lobby.Position != nil || zorg.Week.Matches != 0 {
		t.Errorf("zorgmc sem partidas = %+v", zorg.Week)
	}
}

func TestRunCrownsClosedWeek(t *testing.T) {
	src := fakeSource{players: map[string]fakePlayer{
		"NEYL": {elo: 1800, matches: []fakeMatch{
			{id: "a", at: "2026-12-01T21:00:00Z", won: false, kills: 10, deaths: 20},
			{id: "b", at: "2026-12-03T21:00:00Z", won: false, kills: 12, deaths: 18},
		}},
		"Deadshot7": {elo: 2000, matches: []fakeMatch{
			{id: "c", at: "2026-12-02T21:00:00Z", won: true, kills: 30, deaths: 10, mvps: 5},
			// Domingo 23:30 em Lisboa (inverno): ainda conta para a semana.
			{id: "d", at: "2026-12-06T23:30:00Z", won: true, kills: 28, deaths: 12, mvps: 4},
			// Segunda 00:10: já é a semana seguinte.
			{id: "e", at: "2026-12-07T00:10:00Z", won: true, kills: 1, deaths: 1},
		}},
	}}
	lobby := lobbyOf("L", "NEYL", "Deadshot7")
	prev := &State{
		Version:        StateVersion,
		LastClosedWeek: "2026-11-23",
		Sheriffs:       []SheriffDoc{{Nickname: "kSHARK", WeekStart: "2026-11-23", WeekEnd: "2026-11-29", Score: 80, Matches: 5}},
		Elo:            map[string][]EloPoint{"id-NEYL": {{Date: "2026-11-29", Elo: 1750}}},
	}
	now := mustTime(t, "2026-12-07T00:30:00Z") // segunda, 00:30 em Lisboa

	res, err := Run(t.Context(), src, lobby, prev, now, sheriff.DefaultRules)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	s := res.State.Sheriffs
	if len(s) != 2 || s[1].Nickname != "Deadshot7" || s[1].WeekStart != "2026-11-30" || s[1].WeekEnd != "2026-12-06" || s[1].Matches != 2 {
		t.Fatalf("sheriffs = %+v", s)
	}
	if s[1].Score != 100 {
		t.Errorf("pontuação do Sheriff = %v, esperava 100 (melhor em tudo)", s[1].Score)
	}
	if res.State.LastClosedWeek != "2026-11-30" {
		t.Errorf("last_closed_week = %s", res.State.LastClosedWeek)
	}
	if len(prev.Sheriffs) != 1 {
		t.Error("Run alterou o estado anterior")
	}
	// Semana nova: só a partida "e", ninguém pontua ainda.
	if res.Lobby.Week.Start != "2026-12-07" || res.Lobby.Ranking[0].Score != nil {
		t.Errorf("semana nova = %+v, ranking = %+v", res.Lobby.Week, res.Lobby.Ranking)
	}
	if res.Players["neyl.json"].Player.EloWeekChange != 50 {
		t.Errorf("elo_week_change = %d, esperava 50 (1800 - 1750)", res.Players["neyl.json"].Player.EloWeekChange)
	}

	// Correr outra vez na mesma semana não coroa de novo.
	again, err := Run(t.Context(), src, lobby, &res.State, now.Add(time.Hour), sheriff.DefaultRules)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.State.Sheriffs) != 2 {
		t.Errorf("sheriffs = %d após segunda execução, esperava 2", len(again.State.Sheriffs))
	}
}

func TestRunWeekWithoutMinimumHasNoSheriff(t *testing.T) {
	src := fakeSource{players: map[string]fakePlayer{
		"NEYL": {elo: 1800, matches: []fakeMatch{{id: "a", at: "2026-12-01T21:00:00Z", won: true, kills: 20, deaths: 10}}},
	}}
	prev := &State{Version: StateVersion, LastClosedWeek: "2026-11-23", Elo: map[string][]EloPoint{}}
	res, err := Run(t.Context(), src, lobbyOf("L", "NEYL"), prev, mustTime(t, "2026-12-08T10:00:00Z"), sheriff.DefaultRules)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.State.Sheriffs) != 0 || res.State.LastClosedWeek != "2026-11-30" {
		t.Errorf("state = %+v; semana sem mínimo não tem Sheriff mas fica fechada", res.State)
	}
	if res.Lobby.Sheriffs == nil {
		t.Error("sheriffs deve ser [] e não null no JSON")
	}
}

func TestRunErrors(t *testing.T) {
	ok := fakeSource{players: map[string]fakePlayer{"NEYL": {elo: 1}}}
	lobby := lobbyOf("L", "NEYL")
	now := mustTime(t, "2026-12-02T12:00:00Z")

	tests := []struct {
		name  string
		src   fakeSource
		lobby Lobby
		prev  *State
	}{
		{name: "FACEIT em baixo cancela tudo", src: fakeSource{players: ok.players, err: &faceit.APIError{StatusCode: 503}}, lobby: lobby},
		{name: "key inválida", src: fakeSource{players: ok.players, err: &faceit.APIError{StatusCode: 401}}, lobby: lobby},
		{name: "nenhum jogador encontrado", src: ok, lobby: lobbyOf("L", "x")},
		{name: "lobby inválido", src: ok, lobby: Lobby{Name: "L", Players: []LobbyPlayer{{PlayerID: "a", Nickname: "a"}, {PlayerID: "a", Nickname: "A"}}}},
		{name: "state noutra versão", src: ok, lobby: lobby, prev: &State{Version: 99, LastClosedWeek: "2026-11-23"}},
		{name: "state com semana inválida", src: ok, lobby: lobby, prev: &State{Version: StateVersion, LastClosedWeek: "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Run(t.Context(), tt.src, tt.lobby, tt.prev, now, sheriff.DefaultRules); err == nil {
				t.Fatal("esperava erro")
			}
		})
	}

	_, err := Run(t.Context(), fakeSource{players: ok.players, err: &faceit.APIError{StatusCode: 503}}, lobby, nil, now, sheriff.DefaultRules)
	if !errors.Is(err, faceit.ErrUnavailable) {
		t.Errorf("erro = %v, esperava ErrUnavailable", err)
	}
}

func TestAddEloPoint(t *testing.T) {
	pts := addEloPoint(nil, "2026-12-01", 1700)
	pts = addEloPoint(pts, "2026-12-01", 1710) // mesmo dia: substitui
	pts = addEloPoint(pts, "2026-12-02", 1720)
	if len(pts) != 2 || pts[0].Elo != 1710 || pts[1].Elo != 1720 {
		t.Errorf("pts = %+v", pts)
	}
	old := []EloPoint{{Date: "2026-08-01", Elo: 1}, {Date: "2026-11-01", Elo: 2}}
	if got := addEloPoint(old, "2026-12-01", 3); len(got) != 2 || got[0].Date != "2026-11-01" {
		t.Errorf("pontos com mais de %d dias deviam sair: %+v", eloHistoryDays, got)
	}
}

func TestRoundsFallback(t *testing.T) {
	tests := []struct {
		stats faceit.StatValues
		won   bool
		wantW int
		wantL int
	}{
		{stats: faceit.StatValues{"Final Score": "13", "Rounds": "22"}, won: true, wantW: 13, wantL: 9},
		{stats: faceit.StatValues{"Score": "13 / 9"}, won: false, wantW: 9, wantL: 13},
		{stats: faceit.StatValues{"Score": "9 / 13"}, won: true, wantW: 13, wantL: 9},
		{stats: faceit.StatValues{}, won: true},
	}
	for _, tt := range tests {
		w, l := rounds(tt.stats, tt.won)
		if w != tt.wantW || l != tt.wantL {
			t.Errorf("rounds(%v, %v) = %d-%d, esperava %d-%d", tt.stats, tt.won, w, l, tt.wantW, tt.wantL)
		}
	}
}

func TestParseMatchInvalid(t *testing.T) {
	_, err := parseMatch(faceit.PlayerMatchStats{Stats: faceit.StatValues{"Match Finished At": "1", "Kills": "muitas"}})
	if err == nil {
		t.Error("esperava erro com Kills inválido")
	}
	if _, err := parseMatch(faceit.PlayerMatchStats{Stats: faceit.StatValues{}}); err == nil {
		t.Error("esperava erro sem data")
	}
}

func TestWriteAndLoad(t *testing.T) {
	dir := t.TempDir()
	res := Result{
		Lobby:   LobbyDoc{Lobby: LobbyInfo{Name: "L"}, Sheriffs: []SheriffDoc{}},
		Players: map[string]PlayerDoc{"neyl.json": {Player: PlayerInfo{Nickname: "NEYL"}}},
		State:   State{Version: StateVersion, LastClosedWeek: "2026-11-23", Sheriffs: []SheriffDoc{}, Elo: map[string][]EloPoint{}},
	}
	if err := Write(dir, res); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"lobby.json", "players/neyl.json", "state.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("falta %s: %v", f, err)
		}
	}
	s, err := LoadState(filepath.Join(dir, "state.json"))
	if err != nil || s.LastClosedWeek != "2026-11-23" {
		t.Errorf("LoadState = %+v, %v", s, err)
	}
}

func TestLoadLobby(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "válido", body: `{"name":"L","players":[{"player_id":"1","nickname":"a"},{"player_id":"2","nickname":"b"}]}`},
		{name: "sem nome", body: `{"name":" ","players":[{"player_id":"1","nickname":"a"}]}`, wantErr: true},
		{name: "sem jogadores", body: `{"name":"L","players":[]}`, wantErr: true},
		{name: "sem player_id", body: `{"name":"L","players":[{"nickname":"a"}]}`, wantErr: true},
		{name: "player_id repetido", body: `{"name":"L","players":[{"player_id":"1","nickname":"a"},{"player_id":"1","nickname":"b"}]}`, wantErr: true},
		{name: "formato antigo (só nicks)", body: `{"name":"L","players":["a"]}`, wantErr: true},
		{name: "campo desconhecido", body: `{"name":"L","players":[{"player_id":"1","nickname":"a"}],"x":1}`, wantErr: true},
		{name: "JSON inválido", body: `{`, wantErr: true},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, strconv.Itoa(i)+".json")
			if err := os.WriteFile(path, []byte(tt.body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := LoadLobby(path)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadLobby erro = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
	if _, err := LoadLobby(filepath.Join(dir, "nao-existe.json")); err == nil {
		t.Error("esperava erro com ficheiro inexistente")
	}
}

// O lobby versionado no repositório tem de ser válido.
func TestRepositoryLobbyIsValid(t *testing.T) {
	l, err := LoadLobby("../../../../config/lobby.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Players) != 15 {
		t.Errorf("jogadores = %d, esperava 15", len(l.Players))
	}
}

func TestRunPaginatesUntilOldestOpenWeek(t *testing.T) {
	// 230 partidas na semana em curso: são precisas 3 páginas de 100.
	var ms []fakeMatch
	start := mustTime(t, "2026-11-30T08:00:00Z")
	for i := range 230 {
		at := start.Add(time.Duration(230-i) * 10 * time.Minute) // da mais recente para a mais antiga
		ms = append(ms, fakeMatch{id: "m" + strconv.Itoa(i), at: at.Format(time.RFC3339), won: i%2 == 0, kills: 20, deaths: 15})
	}
	src := fakeSource{players: map[string]fakePlayer{"NEYL": {elo: 2000, matches: ms}}}

	res, err := Run(t.Context(), src, lobbyOf("L", "NEYL"), nil, mustTime(t, "2026-12-03T12:00:00Z"), sheriff.DefaultRules)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Lobby.Ranking[0].Matches; got != 230 {
		t.Errorf("partidas da semana = %d, esperava 230 (paginação)", got)
	}
}

func TestRunMatchDetails(t *testing.T) {
	src := fakeSource{players: map[string]fakePlayer{
		"NEYL": {elo: 2000, matches: []fakeMatch{{id: "m1", at: "2026-12-01T21:00:00Z", won: true, kills: 24, deaths: 12}}},
	}}
	res, err := Run(t.Context(), src, lobbyOf("L", "NEYL"), nil, mustTime(t, "2026-12-02T12:00:00Z"), sheriff.DefaultRules)
	if err != nil {
		t.Fatal(err)
	}
	m := res.Players["neyl.json"].Matches[0]
	if m.FaceitURL != "https://www.faceit.com/en/cs2/room/m1" {
		t.Errorf("faceit_url = %q", m.FaceitURL)
	}
	if m.MapImage != "https://img.test/mirage.jpg" {
		t.Errorf("map_image = %q", m.MapImage)
	}
	if m.Rating <= 0 {
		t.Errorf("rating = %v", m.Rating)
	}
	if res.Players["neyl.json"].Player.PlayerID != "id-NEYL" {
		t.Errorf("player_id = %q", res.Players["neyl.json"].Player.PlayerID)
	}
}

func TestRunWarnsOnNicknameChange(t *testing.T) {
	src := fakeSource{players: map[string]fakePlayer{"NovoNick": {elo: 2000}}}
	lobby := Lobby{Name: "L", Players: []LobbyPlayer{{PlayerID: "id-NovoNick", Nickname: "NickAntigo"}}}
	res, err := Run(t.Context(), src, lobby, nil, mustTime(t, "2026-12-02T12:00:00Z"), sheriff.DefaultRules)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Players["novonick.json"]; !ok {
		t.Errorf("o perfil devia usar o nick atual da FACEIT: %v", res.Players)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "mudou de nick") {
		t.Errorf("warnings = %v", res.Warnings)
	}
}
