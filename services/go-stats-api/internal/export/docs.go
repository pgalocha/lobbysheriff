package export

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/faceit"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/sheriff"
)

func lobbyDoc(lobby Lobby, w sheriff.Week, players []collected, ranking []sheriff.Entry, sheriffs []SheriffDoc, generatedAt string, rules sheriff.Rules) LobbyDoc {
	ids := map[string]bool{}
	for _, c := range players {
		for _, m := range c.matches {
			if w.Contains(m.FinishedAt) {
				ids[m.ID] = true
			}
		}
	}
	rows := make([]RankingRow, 0, len(ranking))
	for _, e := range ranking {
		rows = append(rows, RankingRow{
			Nickname:     e.Nickname,
			Matches:      e.Stats.Matches,
			Wins:         e.Stats.Wins,
			KDRatio:      round(e.Stats.KDRatio, 2),
			ADR:          round(e.Stats.ADR, 1),
			HeadshotPct:  round(e.Stats.HeadshotPct, 0),
			MVPsPerMatch: round(e.Stats.MVPsPerMatch, 1),
			Score:        e.Score,
		})
	}
	return LobbyDoc{
		GeneratedAt: generatedAt,
		Lobby:       LobbyInfo{Name: lobby.Name},
		Rules:       RulesInfo{MinMatches: rules.MinMatches},
		Week: WeekInfo{
			Start:      w.FirstDay(),
			End:        w.LastDay(),
			CrowningAt: w.ClosesAt().UTC().Format(time.RFC3339),
			Matches:    len(ids),
		},
		Ranking:  rows,
		Sheriffs: sheriffs,
	}
}

func playerDoc(c collected, e sheriff.Entry, elo []EloPoint, w sheriff.Week, lobby Lobby, generatedAt string) PlayerDoc {
	p := c.player
	url := strings.ReplaceAll(p.FaceitURL, "{lang}", "en")
	if url == "" {
		url = "https://www.faceit.com/en/players/" + p.Nickname
	}

	var position *int
	if e.Position > 0 {
		position = &e.Position
	}
	breakdown := make([]PartDoc, 0, len(e.Breakdown))
	for _, part := range e.Breakdown {
		breakdown = append(breakdown, PartDoc{
			Metric:    string(part.Metric),
			Value:     metricValue(part.Metric, part.Value),
			PctOfBest: int(math.Round(part.PctOfBest)),
		})
	}
	mvps := round(e.Stats.MVPsPerMatch, 1)

	matches := make([]MatchDoc, 0, recentMatches)
	for _, m := range c.matches[:min(len(c.matches), recentMatches)] {
		hs := 0.0
		if m.Kills > 0 {
			hs = 100 * float64(m.Headshots) / float64(m.Kills)
		}
		matches = append(matches, MatchDoc{
			MatchID:     m.ID,
			FaceitURL:   m.FaceitURL,
			FinishedAt:  m.FinishedAt.UTC().Format(time.RFC3339),
			Map:         m.Map,
			MapImage:    c.mapImages[faceit.MapKey(m.Map)],
			Rating:      round(m.Rating(), 2),
			Won:         m.Won,
			RoundsWon:   m.RoundsWon,
			RoundsLost:  m.RoundsLost,
			Kills:       m.Kills,
			Deaths:      m.Deaths,
			Assists:     m.Assists,
			KDRatio:     round(float64(m.Kills)/float64(max(m.Deaths, 1)), 2),
			ADR:         round(m.ADR, 1),
			HeadshotPct: round(hs, 0),
			MVPs:        m.MVPs,
		})
	}

	return PlayerDoc{
		GeneratedAt: generatedAt,
		Player: PlayerInfo{
			PlayerID:      p.PlayerID,
			Nickname:      p.Nickname,
			Avatar:        p.Avatar,
			Country:       p.Country,
			Region:        c.cs2.Region,
			SkillLevel:    c.cs2.SkillLevel,
			Elo:           c.cs2.FaceitElo,
			EloWeekChange: eloWeekChange(elo, w, c.cs2.FaceitElo),
			FaceitURL:     url,
		},
		Lobby: PlayerLobby{Name: lobby.Name, Position: position, Players: len(lobby.Players)},
		Week: PlayerWeek{
			PeriodStats: PeriodStats{
				Matches:      e.Stats.Matches,
				WinRate:      round(e.Stats.WinRate, 0),
				KDRatio:      round(e.Stats.KDRatio, 2),
				ADR:          round(e.Stats.ADR, 1),
				HeadshotPct:  round(e.Stats.HeadshotPct, 0),
				MVPsPerMatch: &mvps,
			},
			Start:     w.FirstDay(),
			End:       w.LastDay(),
			Wins:      e.Stats.Wins,
			Score:     e.Score,
			Breakdown: breakdown,
		},
		Lifetime:   lifetimeStats(c.lifetime),
		EloHistory: elo,
		Matches:    matches,
	}
}

func metricValue(m sheriff.Metric, v float64) float64 {
	switch m {
	case sheriff.KDRatio:
		return round(v, 2)
	case sheriff.HeadshotPct, sheriff.WinRate:
		return round(v, 0)
	default:
		return round(v, 1)
	}
}

// lifetimeStats lê o lifetime da FACEIT. Atenção: "K/D Ratio" e
// "Total Headshots %" são somas; as médias estão nas chaves "Average ...".
// O lifetime não tem MVPs.
func lifetimeStats(l map[string]any) PeriodStats {
	return PeriodStats{
		Matches:     int(number(l["Matches"])),
		WinRate:     round(number(l["Win Rate %"]), 0),
		KDRatio:     round(number(l["Average K/D Ratio"]), 2),
		ADR:         round(number(l["ADR"]), 1),
		HeadshotPct: round(number(l["Average Headshots %"]), 0),
	}
}

// number aceita os valores do lifetime, que vêm como texto ou número.
func number(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}

func round(x float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(x*p) / p
}
