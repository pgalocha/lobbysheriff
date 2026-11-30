// Package export recolhe da FACEIT os dados de um lobby e gera os ficheiros
// JSON estáticos que o frontend lê no GitHub Pages: lobby.json,
// players/<nick>.json e state.json (o estado que passa de uma execução para a
// seguinte).
//
// Corre de hora a hora no GitHub Actions. Em cada execução:
//   - pede à FACEIT o perfil, o lifetime, o histórico e as estatísticas por
//     partida de cada jogador (só contam partidas BO1 de matchmaking);
//   - calcula o ranking da semana em curso (internal/sheriff);
//   - fecha as semanas que terminaram desde a última execução e coroa o
//     Sheriff de cada uma (sem Sheriff se ninguém atingiu o mínimo);
//   - acrescenta o Elo do dia ao histórico de cada jogador.
package export

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/faceit"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/sheriff"
)

// Source é o que o export precisa da FACEIT (*faceit.Client implementa-o).
type Source interface {
	GetPlayerByNickname(ctx context.Context, nickname string) (faceit.Player, error)
	GetPlayerStats(ctx context.Context, playerID, gameID string) (faceit.PlayerStats, error)
	GetPlayerHistory(ctx context.Context, playerID string, opts faceit.HistoryOptions) (faceit.MatchHistory, error)
	GetPlayerMatchStats(ctx context.Context, playerID, gameID string, opts faceit.MatchStatsOptions) (faceit.PlayerMatchStatsList, error)
}

const (
	// fetchLimit: partidas pedidas por jogador e por execução (máximo da
	// FACEIT). Cobre a semana em curso e a anterior mesmo para quem joga muito.
	fetchLimit = 100
	// recentMatches: partidas mostradas no perfil.
	recentMatches = 10
	// eloHistoryDays: dias de histórico de Elo guardados.
	eloHistoryDays = 90
	// competitionMatchmaking é a fila normal (exclui hubs e campeonatos).
	competitionMatchmaking = "matchmaking"
)

// Result é o que uma execução produz.
type Result struct {
	Lobby LobbyDoc
	// Players: perfil de cada jogador, por nome de ficheiro (nick em minúsculas).
	Players map[string]PlayerDoc
	State   State
	// Warnings: problemas que não impedem a publicação (ex.: nick inexistente).
	Warnings []string
}

// collected são os dados de um jogador vindos da FACEIT.
type collected struct {
	player   faceit.Player
	cs2      faceit.PlayerGame
	lifetime map[string]any
	// matches: partidas BO1 de matchmaking, da mais recente para a mais antiga.
	matches []sheriff.Match
}

// Run recolhe os dados do lobby e calcula tudo. prev é o estado da execução
// anterior (nil na primeira: a galeria começa vazia e a semana em curso é a
// primeira a ser fechada).
func Run(ctx context.Context, src Source, lobby Lobby, prev *State, now time.Time, rules sheriff.Rules) (Result, error) {
	if err := lobby.Validate(); err != nil {
		return Result{}, err
	}
	state, err := nextState(prev, now)
	if err != nil {
		return Result{}, err
	}

	res := Result{Players: map[string]PlayerDoc{}}
	var players []collected
	var missing []string
	for _, nick := range lobby.Players {
		c, err := collect(ctx, src, nick, &res.Warnings)
		if errors.Is(err, errMissingPlayer) {
			missing = append(missing, nick)
			res.Warnings = append(res.Warnings, err.Error())
			continue
		}
		if err != nil {
			// Qualquer outro erro (key inválida, FACEIT em baixo) cancela a
			// execução: mais vale manter o site anterior do que publicar dados
			// incompletos.
			return Result{}, err
		}
		players = append(players, c)
	}
	if len(players) == 0 {
		return Result{}, errors.New("nenhum jogador do lobby foi encontrado na FACEIT")
	}

	current := sheriff.WeekOf(now, sheriff.Lisbon)
	closeWeeks(&state, players, current, rules)
	today := now.In(sheriff.Lisbon).Format(time.DateOnly)
	for _, c := range players {
		state.Elo[c.player.PlayerID] = addEloPoint(state.Elo[c.player.PlayerID], today, c.cs2.FaceitElo)
	}

	ranking := sheriff.Rank(weekPlayers(players, current), rules)
	generatedAt := now.UTC().Format(time.RFC3339)
	res.Lobby = lobbyDoc(lobby, current, players, ranking, state.Sheriffs, generatedAt, rules)
	res.Lobby.Missing = missing

	byID := make(map[string]sheriff.Entry, len(ranking))
	for _, e := range ranking {
		byID[e.PlayerID] = e
	}
	for _, c := range players {
		doc := playerDoc(c, byID[c.player.PlayerID], state.Elo[c.player.PlayerID], current, lobby, generatedAt)
		res.Players[FileName(c.player.Nickname)] = doc
	}
	res.State = state
	return res, nil
}

// FileName é o nome do ficheiro do perfil (o frontend usa o nick em minúsculas).
func FileName(nickname string) string {
	return strings.ToLower(nickname) + ".json"
}

var errMissingPlayer = errors.New("jogador não encontrado")

func collect(ctx context.Context, src Source, nick string, warnings *[]string) (collected, error) {
	p, err := src.GetPlayerByNickname(ctx, nick)
	if errors.Is(err, faceit.ErrNotFound) {
		return collected{}, fmt.Errorf("%w: %q não existe na FACEIT (mudou de nick?)", errMissingPlayer, nick)
	}
	if err != nil {
		return collected{}, fmt.Errorf("procurar %q: %w", nick, err)
	}
	cs2, ok := p.CS2()
	if !ok {
		return collected{}, fmt.Errorf("%w: %q não tem perfil de CS2", errMissingPlayer, nick)
	}

	stats, err := src.GetPlayerStats(ctx, p.PlayerID, faceit.GameCS2)
	if err != nil && !errors.Is(err, faceit.ErrNotFound) {
		return collected{}, fmt.Errorf("estatísticas de %q: %w", nick, err)
	}
	hist, err := src.GetPlayerHistory(ctx, p.PlayerID, faceit.HistoryOptions{Game: faceit.GameCS2, Limit: fetchLimit})
	if err != nil {
		return collected{}, fmt.Errorf("histórico de %q: %w", nick, err)
	}
	list, err := src.GetPlayerMatchStats(ctx, p.PlayerID, faceit.GameCS2, faceit.MatchStatsOptions{Limit: fetchLimit})
	if err != nil {
		return collected{}, fmt.Errorf("partidas de %q: %w", nick, err)
	}

	// O endpoint de estatísticas por partida não indica o tipo de competição;
	// o histórico sim. Só ficam partidas de matchmaking, terminadas e BO1.
	mm := make(map[string]bool, len(hist.Items))
	for _, h := range hist.Items {
		if h.CompetitionType == competitionMatchmaking && strings.EqualFold(h.Status, "finished") {
			mm[h.MatchID] = true
		}
	}
	c := collected{player: p, cs2: cs2, lifetime: stats.Lifetime}
	for _, item := range list.Items {
		if !mm[item.MatchID()] {
			continue
		}
		if bo := item.Stats["Best Of"]; bo != "" && bo != "1" {
			continue
		}
		m, err := parseMatch(item)
		if err != nil {
			*warnings = append(*warnings, fmt.Sprintf("%s: partida %s ignorada: %v", nick, item.MatchID(), err))
			continue
		}
		c.matches = append(c.matches, m)
	}
	slices.SortFunc(c.matches, func(a, b sheriff.Match) int { return b.FinishedAt.Compare(a.FinishedAt) })
	return c, nil
}

// parseMatch converte as estatísticas da FACEIT (texto) numa partida.
func parseMatch(item faceit.PlayerMatchStats) (sheriff.Match, error) {
	s := item.Stats
	finished, ok := item.FinishedAt()
	if !ok {
		return sheriff.Match{}, errors.New(`sem "Match Finished At"`)
	}
	var p parser
	m := sheriff.Match{
		ID:         item.MatchID(),
		FinishedAt: finished,
		Map:        s["Map"],
		Won:        s["Result"] == "1",
		Kills:      p.int(s, "Kills"),
		Deaths:     p.int(s, "Deaths"),
		Assists:    p.int(s, "Assists"),
		Headshots:  p.int(s, "Headshots"),
		MVPs:       p.int(s, "MVPs"),
		ADR:        p.float(s, "ADR"),
	}
	if p.err != nil {
		return sheriff.Match{}, p.err
	}
	m.RoundsWon, m.RoundsLost = rounds(s, m.Won)
	return m, nil
}

// rounds devolve as rondas ganhas e perdidas pela equipa do jogador. "Final
// Score" é o resultado da equipa do jogador e "Rounds" o total; "Score"
// ("13 / 9") não diz qual dos lados é o do jogador, por isso só serve de
// alternativa, combinado com o resultado.
func rounds(s faceit.StatValues, won bool) (int, int) {
	final, err1 := strconv.Atoi(s["Final Score"])
	total, err2 := strconv.Atoi(s["Rounds"])
	if err1 == nil && err2 == nil && total >= final {
		return final, total - final
	}
	a, b, ok := strings.Cut(s["Score"], "/")
	if !ok {
		return 0, 0
	}
	x, err1 := strconv.Atoi(strings.TrimSpace(a))
	y, err2 := strconv.Atoi(strings.TrimSpace(b))
	if err1 != nil || err2 != nil {
		return 0, 0
	}
	if won {
		return max(x, y), min(x, y)
	}
	return min(x, y), max(x, y)
}

type parser struct{ err error }

func (p *parser) int(s faceit.StatValues, key string) int {
	v, ok := s[key]
	if !ok || v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil && p.err == nil {
		p.err = fmt.Errorf("%q inválido: %q", key, v)
	}
	return n
}

func (p *parser) float(s faceit.StatValues, key string) float64 {
	v, ok := s[key]
	if !ok || v == "" {
		return 0
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil && p.err == nil {
		p.err = fmt.Errorf("%q inválido: %q", key, v)
	}
	return f
}

// nextState parte do estado anterior. Na primeira execução não há histórico:
// a semana anterior conta como fechada e a galeria começa vazia.
func nextState(prev *State, now time.Time) (State, error) {
	if prev == nil {
		return State{
			Version:        StateVersion,
			LastClosedWeek: sheriff.WeekOf(now, sheriff.Lisbon).Prev().FirstDay(),
			Sheriffs:       []SheriffDoc{},
			Elo:            map[string][]EloPoint{},
		}, nil
	}
	if prev.Version != StateVersion {
		return State{}, fmt.Errorf("state.json na versão %d; esta versão do export só lê a %d", prev.Version, StateVersion)
	}
	if _, err := sheriff.ParseWeek(prev.LastClosedWeek, sheriff.Lisbon); err != nil {
		return State{}, fmt.Errorf("state.json: last_closed_week inválida %q: %w", prev.LastClosedWeek, err)
	}
	s := State{
		Version:        StateVersion,
		LastClosedWeek: prev.LastClosedWeek,
		Sheriffs:       slices.Clone(prev.Sheriffs),
		Elo:            make(map[string][]EloPoint, len(prev.Elo)),
	}
	if s.Sheriffs == nil {
		s.Sheriffs = []SheriffDoc{}
	}
	for id, pts := range prev.Elo {
		s.Elo[id] = slices.Clone(pts)
	}
	return s, nil
}

// closeWeeks coroa o Sheriff de cada semana terminada desde a última fechada.
func closeWeeks(state *State, players []collected, current sheriff.Week, rules sheriff.Rules) {
	last, _ := sheriff.ParseWeek(state.LastClosedWeek, sheriff.Lisbon) // validada em nextState
	for w := last.Next(); w.Start.Before(current.Start); w = w.Next() {
		if winner, ok := sheriff.Winner(sheriff.Rank(weekPlayers(players, w), rules)); ok {
			state.Sheriffs = append(state.Sheriffs, SheriffDoc{
				PlayerID:  winner.PlayerID,
				Nickname:  winner.Nickname,
				WeekStart: w.FirstDay(),
				WeekEnd:   w.LastDay(),
				Score:     *winner.Score,
				Matches:   winner.Stats.Matches,
			})
		}
		state.LastClosedWeek = w.FirstDay()
	}
}

func weekPlayers(players []collected, w sheriff.Week) []sheriff.Player {
	out := make([]sheriff.Player, 0, len(players))
	for _, c := range players {
		p := sheriff.Player{ID: c.player.PlayerID, Nickname: c.player.Nickname}
		for _, m := range c.matches {
			if w.Contains(m.FinishedAt) {
				p.Matches = append(p.Matches, m)
			}
		}
		out = append(out, p)
	}
	return out
}

// addEloPoint guarda um ponto por dia (o último do dia prevalece) e só os
// últimos eloHistoryDays dias.
func addEloPoint(pts []EloPoint, day string, elo int) []EloPoint {
	if n := len(pts); n > 0 && pts[n-1].Date == day {
		pts[n-1].Elo = elo
	} else {
		pts = append(pts, EloPoint{Date: day, Elo: elo})
	}
	cutoff := mustDay(day).AddDate(0, 0, -eloHistoryDays).Format(time.DateOnly)
	i := 0
	for i < len(pts) && pts[i].Date < cutoff {
		i++
	}
	return pts[i:]
}

func mustDay(day string) time.Time {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		panic(err) // só recebe datas geradas por Format(time.DateOnly)
	}
	return t
}

// eloWeekChange compara com o último Elo antes da semana (ou o primeiro da
// semana, se não houver).
func eloWeekChange(pts []EloPoint, w sheriff.Week, elo int) int {
	first := w.FirstDay()
	base := -1
	for _, p := range pts {
		if p.Date < first {
			base = p.Elo
			continue
		}
		if base < 0 {
			base = p.Elo
		}
		break
	}
	if base < 0 {
		return 0
	}
	return elo - base
}
