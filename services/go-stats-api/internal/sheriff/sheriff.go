// Package sheriff calcula o ranking semanal de um lobby e o "LobbySheriff da
// Semana".
//
// Regras:
//   - Só contam partidas BO1 de matchmaking (o filtro é feito por quem chama).
//   - A semana vai de segunda 00:00 a domingo 23:59, hora de Lisboa.
//   - Pontua quem tiver pelo menos Rules.MinMatches partidas na semana.
//   - Cada métrica (K/D, ADR, HS%, % de vitórias, MVPs por partida) vale a
//     percentagem do melhor do lobby nessa semana; a pontuação (0-100) é a
//     média pesada dessas percentagens.
//   - Empate na pontuação: ganha quem jogou mais partidas.
//   - Se ninguém atingir o mínimo, a semana não tem Sheriff.
package sheriff

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// Metric identifica uma métrica da pontuação (nomes iguais aos do JSON).
type Metric string

// Métricas da pontuação, pela ordem em que são mostradas.
const (
	KDRatio      Metric = "kd_ratio"
	ADR          Metric = "adr"
	HeadshotPct  Metric = "headshot_pct"
	WinRate      Metric = "win_rate"
	MVPsPerMatch Metric = "mvps_per_match"
)

// Metrics é a lista das métricas, pela ordem de apresentação.
var Metrics = []Metric{KDRatio, ADR, HeadshotPct, WinRate, MVPsPerMatch}

// Rules são as regras configuráveis da pontuação.
type Rules struct {
	MinMatches int
	// Weights: peso de cada métrica. Métricas ausentes valem 0; todas a 0
	// (ou nil) = pesos iguais.
	Weights map[Metric]float64
}

// DefaultRules são as regras atuais: mínimo de 2 partidas e pesos iguais (os
// pesos finais ainda não foram definidos).
var DefaultRules = Rules{MinMatches: 2}

// Match é a participação de um jogador numa partida BO1.
type Match struct {
	ID         string
	FinishedAt time.Time
	Map        string
	Won        bool
	RoundsWon  int
	RoundsLost int
	Kills      int
	Deaths     int
	Assists    int
	Headshots  int
	MVPs       int
	ADR        float64
	// Rondas com 2, 3, 4 e 5 kills (Double/Triple/Quadro/Penta Kills).
	DoubleKills, TripleKills, QuadroKills, PentaKills int
	// FaceitURL: sala da partida na FACEIT.
	FaceitURL string
}

// Rounds devolve o número de rondas jogadas.
func (m Match) Rounds() int { return m.RoundsWon + m.RoundsLost }

// Médias de referência do Rating 1.0 da HLTV.
const (
	ratingAvgKPR = 0.679 // kills por ronda
	ratingAvgSPR = 0.317 // sobrevivências por ronda
	ratingAvgRMK = 1.277 // pontos de multi-kill por ronda
)

// Rating devolve o Rating 1.0 da HLTV da partida (a FACEIT não fornece
// rating). As rondas com uma kill deduzem-se das kills que não fazem parte
// de multi-kills. Devolve 0 se não houver rondas.
func (m Match) Rating() float64 {
	rounds := float64(m.Rounds())
	if rounds == 0 {
		return 0
	}
	multi := 2*m.DoubleKills + 3*m.TripleKills + 4*m.QuadroKills + 5*m.PentaKills
	single := max(m.Kills-multi, 0)
	rmk := float64(single + 4*m.DoubleKills + 9*m.TripleKills + 16*m.QuadroKills + 25*m.PentaKills)

	kill := float64(m.Kills) / rounds / ratingAvgKPR
	survival := (rounds - float64(m.Deaths)) / rounds / ratingAvgSPR
	multiKill := rmk / rounds / ratingAvgRMK
	return max((kill+0.7*survival+multiKill)/2.7, 0)
}

// Stats são as métricas agregadas de um conjunto de partidas.
type Stats struct {
	Matches      int
	Wins         int
	KDRatio      float64
	ADR          float64
	HeadshotPct  float64
	WinRate      float64
	MVPsPerMatch float64
}

// Value devolve o valor de uma métrica.
func (s Stats) Value(m Metric) float64 {
	switch m {
	case KDRatio:
		return s.KDRatio
	case ADR:
		return s.ADR
	case HeadshotPct:
		return s.HeadshotPct
	case WinRate:
		return s.WinRate
	case MVPsPerMatch:
		return s.MVPsPerMatch
	default:
		return 0
	}
}

// Aggregate agrega partidas. K/D e HS% usam os totais (kills/mortes,
// headshots/kills); o ADR é pesado pelo número de rondas de cada partida.
func Aggregate(matches []Match) Stats {
	var s Stats
	var kills, deaths, headshots, mvps, rounds int
	var damage, adrSum float64
	for _, m := range matches {
		s.Matches++
		if m.Won {
			s.Wins++
		}
		kills += m.Kills
		deaths += m.Deaths
		headshots += m.Headshots
		mvps += m.MVPs
		rounds += m.Rounds()
		damage += m.ADR * float64(m.Rounds())
		adrSum += m.ADR
	}
	if s.Matches == 0 {
		return s
	}
	n := float64(s.Matches)
	s.KDRatio = float64(kills) / float64(max(deaths, 1))
	if kills > 0 {
		s.HeadshotPct = 100 * float64(headshots) / float64(kills)
	}
	if rounds > 0 {
		s.ADR = damage / float64(rounds)
	} else {
		s.ADR = adrSum / n
	}
	s.WinRate = 100 * float64(s.Wins) / n
	s.MVPsPerMatch = float64(mvps) / n
	return s
}

// Player são as partidas de um jogador num período.
type Player struct {
	ID       string
	Nickname string
	Matches  []Match
}

// Part é o contributo de uma métrica para a pontuação.
type Part struct {
	Metric Metric
	Value  float64
	// PctOfBest: valor em % do melhor do lobby (0-100), entre quem pontua.
	PctOfBest float64
}

// Entry é uma linha do ranking.
type Entry struct {
	PlayerID string
	Nickname string
	Stats    Stats
	// Score: 0-100 com uma casa decimal; nil abaixo do mínimo de partidas.
	Score *float64
	// Position: 1, 2, ...; 0 para quem não pontua.
	Position  int
	Breakdown []Part
}

// Rank calcula o ranking: primeiro quem pontua (pontuação descendente; empate:
// mais partidas; depois nickname), a seguir quem não atingiu o mínimo (por
// partidas). Não altera players.
func Rank(players []Player, rules Rules) []Entry {
	entries := make([]Entry, len(players))
	best := make(map[Metric]float64, len(Metrics))
	for i, p := range players {
		st := Aggregate(p.Matches)
		entries[i] = Entry{PlayerID: p.ID, Nickname: p.Nickname, Stats: st}
		if qualifies(st, rules) {
			for _, m := range Metrics {
				best[m] = max(best[m], st.Value(m))
			}
		}
	}

	weights, total := normalizedWeights(rules.Weights)
	for i := range entries {
		e := &entries[i]
		var sum float64
		for _, m := range Metrics {
			pct := 0.0
			if best[m] > 0 {
				pct = min(100*e.Stats.Value(m)/best[m], 100)
			}
			e.Breakdown = append(e.Breakdown, Part{Metric: m, Value: e.Stats.Value(m), PctOfBest: pct})
			sum += weights[m] * pct
		}
		if qualifies(e.Stats, rules) {
			score := round(sum/total, 1)
			e.Score = &score
		}
	}

	slices.SortStableFunc(entries, func(a, b Entry) int {
		switch {
		case a.Score != nil && b.Score == nil:
			return -1
		case a.Score == nil && b.Score != nil:
			return 1
		case a.Score != nil:
			if c := cmp.Compare(*b.Score, *a.Score); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(b.Stats.Matches, a.Stats.Matches); c != 0 {
			return c
		}
		return cmp.Compare(a.Nickname, b.Nickname)
	})
	for i := range entries {
		if entries[i].Score != nil {
			entries[i].Position = i + 1
		}
	}
	return entries
}

// Winner devolve o 1.º do ranking, ou false se ninguém pontuou.
func Winner(entries []Entry) (Entry, bool) {
	if len(entries) > 0 && entries[0].Position == 1 {
		return entries[0], true
	}
	return Entry{}, false
}

func qualifies(s Stats, r Rules) bool {
	return s.Matches > 0 && s.Matches >= r.MinMatches
}

func normalizedWeights(w map[Metric]float64) (map[Metric]float64, float64) {
	out := make(map[Metric]float64, len(Metrics))
	var total float64
	for _, m := range Metrics {
		out[m] = max(w[m], 0)
		total += out[m]
	}
	if total == 0 {
		for _, m := range Metrics {
			out[m] = 1
		}
		total = float64(len(Metrics))
	}
	return out, total
}

func round(x float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(x*p) / p
}
