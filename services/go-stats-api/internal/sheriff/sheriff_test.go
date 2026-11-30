package sheriff

import (
	"math"
	"testing"
	"time"
)

func match(won bool, kills, deaths, hs, mvps int, adr float64) Match {
	rw, rl := 13, 9
	if !won {
		rw, rl = 9, 13
	}
	return Match{Won: won, Kills: kills, Deaths: deaths, Headshots: hs, MVPs: mvps, ADR: adr, RoundsWon: rw, RoundsLost: rl}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestAggregate(t *testing.T) {
	tests := []struct {
		name    string
		matches []Match
		want    Stats
	}{
		{name: "sem partidas", want: Stats{}},
		{
			name:    "uma partida",
			matches: []Match{match(true, 20, 10, 10, 3, 90)},
			want:    Stats{Matches: 1, Wins: 1, KDRatio: 2, ADR: 90, HeadshotPct: 50, WinRate: 100, MVPsPerMatch: 3},
		},
		{
			name: "totais e ADR pesado por rondas",
			matches: []Match{
				{Won: true, Kills: 30, Deaths: 10, Headshots: 15, MVPs: 4, ADR: 100, RoundsWon: 13, RoundsLost: 7}, // 20 rondas
				{Won: false, Kills: 10, Deaths: 10, Headshots: 5, MVPs: 0, ADR: 50, RoundsWon: 10, RoundsLost: 20}, // 30 rondas
			},
			// K/D 40/20; HS 20/40; ADR (100*20+50*30)/50 = 70
			want: Stats{Matches: 2, Wins: 1, KDRatio: 2, ADR: 70, HeadshotPct: 50, WinRate: 50, MVPsPerMatch: 2},
		},
		{
			name:    "sem mortes nem kills",
			matches: []Match{match(false, 0, 0, 0, 0, 0)},
			want:    Stats{Matches: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Aggregate(tt.matches)
			for _, m := range Metrics {
				if !near(got.Value(m), tt.want.Value(m)) {
					t.Errorf("%s = %v, esperava %v", m, got.Value(m), tt.want.Value(m))
				}
			}
			if got.Matches != tt.want.Matches || got.Wins != tt.want.Wins {
				t.Errorf("partidas/vitórias = %d/%d, esperava %d/%d", got.Matches, got.Wins, tt.want.Matches, tt.want.Wins)
			}
		})
	}
}

func player(nick string, ms ...Match) Player {
	return Player{ID: "id-" + nick, Nickname: nick, Matches: ms}
}

func TestRank(t *testing.T) {
	strong := match(true, 30, 10, 18, 5, 110)
	weak := match(false, 10, 20, 2, 0, 50)

	tests := []struct {
		name  string
		in    []Player
		rules Rules
		want  []string // nicknames por ordem
		pos   []int
	}{
		{
			name:  "melhor em tudo fica em 1.º",
			in:    []Player{player("b", weak, weak), player("a", strong, strong)},
			rules: DefaultRules,
			want:  []string{"a", "b"},
			pos:   []int{1, 2},
		},
		{
			name:  "abaixo do mínimo fica no fim, sem posição",
			in:    []Player{player("solo", strong), player("dupla", weak, weak), player("ninguem")},
			rules: DefaultRules,
			want:  []string{"dupla", "solo", "ninguem"},
			pos:   []int{1, 0, 0},
		},
		{
			name:  "empate na pontuação: mais partidas primeiro",
			in:    []Player{player("dois", strong, strong), player("tres", strong, strong, strong)},
			rules: DefaultRules,
			want:  []string{"tres", "dois"},
			pos:   []int{1, 2},
		},
		{
			name:  "ninguém atinge o mínimo",
			in:    []Player{player("a", strong), player("b")},
			rules: DefaultRules,
			want:  []string{"a", "b"},
			pos:   []int{0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Rank(tt.in, tt.rules)
			for i, e := range got {
				if e.Nickname != tt.want[i] || e.Position != tt.pos[i] {
					t.Errorf("[%d] = %s (pos %d), esperava %s (pos %d)", i, e.Nickname, e.Position, tt.want[i], tt.pos[i])
				}
				if (e.Position == 0) != (e.Score == nil) {
					t.Errorf("%s: posição %d e pontuação %v incoerentes", e.Nickname, e.Position, e.Score)
				}
			}
		})
	}
}

func TestRankScore(t *testing.T) {
	// a é o melhor em tudo → 100; b tem metade em tudo → 50.
	a := Match{Won: true, Kills: 20, Deaths: 10, Headshots: 10, MVPs: 4, ADR: 100, RoundsWon: 13, RoundsLost: 7}
	b := Match{Won: true, Kills: 10, Deaths: 10, Headshots: 2, MVPs: 2, ADR: 50, RoundsWon: 13, RoundsLost: 7}
	bLoss := b
	bLoss.Won = false

	got := Rank([]Player{player("a", a, a), player("b", b, bLoss)}, DefaultRules)
	if *got[0].Score != 100 {
		t.Errorf("a = %v, esperava 100", *got[0].Score)
	}
	// b: K/D 1 (50%), ADR 50 (50%), HS 20% vs 50% (40%), vitórias 50% (50%), MVPs 2 (50%) → 48
	if *got[1].Score != 48 {
		t.Errorf("b = %v, esperava 48", *got[1].Score)
	}
	if p := got[1].Breakdown[2]; p.Metric != HeadshotPct || !near(p.PctOfBest, 40) {
		t.Errorf("breakdown HS%% = %+v", p)
	}

	// Pesos: só o K/D conta → b fica com 50.
	only := Rank([]Player{player("a", a, a), player("b", b, bLoss)}, Rules{MinMatches: 2, Weights: map[Metric]float64{KDRatio: 1}})
	if *only[1].Score != 50 {
		t.Errorf("b só com K/D = %v, esperava 50", *only[1].Score)
	}
}

func TestRankNotQualifiedDoesNotSetBest(t *testing.T) {
	// Quem não pontua não pode baixar a percentagem dos outros.
	super := match(true, 50, 5, 40, 10, 200)
	normal := match(true, 20, 10, 10, 2, 80)
	got := Rank([]Player{player("um-jogo", super), player("normal", normal, normal)}, DefaultRules)
	if got[0].Nickname != "normal" || *got[0].Score != 100 {
		t.Errorf("ranking = %s %v, esperava normal com 100", got[0].Nickname, got[0].Score)
	}
}

func TestWinner(t *testing.T) {
	strong := match(true, 30, 10, 18, 5, 110)
	if _, ok := Winner(Rank([]Player{player("a", strong)}, DefaultRules)); ok {
		t.Error("sem ninguém com o mínimo não há Sheriff")
	}
	w, ok := Winner(Rank([]Player{player("a", strong, strong), player("b")}, DefaultRules))
	if !ok || w.Nickname != "a" {
		t.Errorf("Winner = %v %v", w.Nickname, ok)
	}
	if _, ok := Winner(nil); ok {
		t.Error("lista vazia não tem Sheriff")
	}
}

func TestWeekOf(t *testing.T) {
	tests := []struct {
		name string
		at   string // RFC 3339
		want string // segunda-feira
	}{
		{name: "segunda 00:00", at: "2026-11-30T00:00:00Z", want: "2026-11-30"},
		{name: "domingo 23:59 Lisboa (inverno, UTC+0)", at: "2026-12-06T23:59:00Z", want: "2026-11-30"},
		{name: "segunda 00:00 Lisboa é nova semana", at: "2026-12-07T00:00:00Z", want: "2026-12-07"},
		{name: "verão: domingo 23:30 Lisboa = 22:30 UTC", at: "2026-06-28T22:30:00Z", want: "2026-06-22"},
		{name: "verão: segunda 00:30 Lisboa = domingo 23:30 UTC", at: "2026-06-28T23:30:00Z", want: "2026-06-29"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339, tt.at)
			if err != nil {
				t.Fatal(err)
			}
			w := WeekOf(at, Lisbon)
			if w.FirstDay() != tt.want {
				t.Errorf("WeekOf = %s, esperava %s", w.FirstDay(), tt.want)
			}
			if !w.Contains(at) {
				t.Error("a semana não contém o próprio instante")
			}
		})
	}
}

func TestWeekBoundaries(t *testing.T) {
	w, err := ParseWeek("2026-11-30", Lisbon)
	if err != nil {
		t.Fatal(err)
	}
	if w.LastDay() != "2026-12-06" || w.Next().FirstDay() != "2026-12-07" || w.Prev().FirstDay() != "2026-11-23" {
		t.Errorf("semana %s–%s, seguinte %s, anterior %s", w.FirstDay(), w.LastDay(), w.Next().FirstDay(), w.Prev().FirstDay())
	}
	if got := w.ClosesAt().UTC().Format(time.RFC3339); got != "2026-12-06T23:59:00Z" {
		t.Errorf("ClosesAt = %s", got)
	}
	// Semana com mudança para a hora de verão (29 mar 2026): 167 horas.
	dst, _ := ParseWeek("2026-03-23", Lisbon)
	if h := dst.End().Sub(dst.Start).Hours(); h != 167 {
		t.Errorf("semana com mudança de hora tem %v horas, esperava 167", h)
	}
	if _, err := ParseWeek("ontem", Lisbon); err == nil {
		t.Error("esperava erro com data inválida")
	}
}

func TestRating(t *testing.T) {
	tests := []struct {
		name string
		m    Match
		want float64
	}{
		{name: "sem rondas", m: Match{}, want: 0},
		{
			// Jogador "médio": KPR 0.679, SPR 0.317 e RMK 1.277 dão 1.0.
			name: "médias de referência",
			m:    Match{RoundsWon: 500, RoundsLost: 500, Kills: 679, Deaths: 683, DoubleKills: 299},
			want: 1.0,
		},
		{
			// 24 rondas, 24 kills (1 por ronda), 12 mortes.
			// KR 1/0.679 = 1.4728; SR 0.5/0.317 = 1.5773; RMK 1/1.277 = 0.7831
			// (1.4728 + 0.7*1.5773 + 0.7831) / 2.7 = 1.2445
			name: "uma kill por ronda",
			m:    Match{RoundsWon: 13, RoundsLost: 11, Kills: 24, Deaths: 12},
			want: 1.2445,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.Rating(); math.Abs(got-tt.want) > 0.001 {
				t.Errorf("Rating = %.4f, esperava %.4f", got, tt.want)
			}
		})
	}
}
