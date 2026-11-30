package export

// Documentos JSON lidos pelo frontend (frontend/src/types.ts). O formato segue
// o das futuras respostas da API: snake_case.

// LobbyDoc é o lobby.json: ranking da semana e Galeria de Sheriffs.
type LobbyDoc struct {
	Sample      bool         `json:"sample"`
	GeneratedAt string       `json:"generated_at"`
	Lobby       LobbyInfo    `json:"lobby"`
	Rules       RulesInfo    `json:"rules"`
	Week        WeekInfo     `json:"week"`
	Ranking     []RankingRow `json:"ranking"`
	Sheriffs    []SheriffDoc `json:"sheriffs"`
	Missing     []string     `json:"missing,omitempty"`
}

// LobbyInfo identifica o lobby.
type LobbyInfo struct {
	Name string `json:"name"`
}

// RulesInfo são as regras mostradas na página.
type RulesInfo struct {
	MinMatches int `json:"min_matches"`
}

// WeekInfo é a semana em curso.
type WeekInfo struct {
	Start      string `json:"start"`
	End        string `json:"end"`
	CrowningAt string `json:"crowning_at"`
	// Matches: partidas BO1 distintas jogadas por jogadores do lobby.
	Matches int `json:"matches"`
}

// RankingRow é uma linha do ranking semanal.
type RankingRow struct {
	Nickname     string   `json:"nickname"`
	Matches      int      `json:"matches"`
	Wins         int      `json:"wins"`
	KDRatio      float64  `json:"kd_ratio"`
	ADR          float64  `json:"adr"`
	HeadshotPct  float64  `json:"headshot_pct"`
	MVPsPerMatch float64  `json:"mvps_per_match"`
	Score        *float64 `json:"score"`
}

// SheriffDoc é um Sheriff coroado (equivale a uma linha de weekly_sheriffs).
type SheriffDoc struct {
	PlayerID  string  `json:"player_id"`
	Nickname  string  `json:"nickname"`
	WeekStart string  `json:"week_start"`
	WeekEnd   string  `json:"week_end"`
	Score     float64 `json:"score"`
	Matches   int     `json:"matches"`
}

// PlayerDoc é o players/<nick>.json: perfil de um jogador.
type PlayerDoc struct {
	Sample      bool        `json:"sample"`
	GeneratedAt string      `json:"generated_at"`
	Player      PlayerInfo  `json:"player"`
	Lobby       PlayerLobby `json:"lobby"`
	Week        PlayerWeek  `json:"week"`
	Lifetime    PeriodStats `json:"lifetime"`
	EloHistory  []EloPoint  `json:"elo_history"`
	Matches     []MatchDoc  `json:"matches"`
}

// PlayerInfo são os dados do perfil FACEIT.
type PlayerInfo struct {
	PlayerID      string `json:"player_id"`
	Nickname      string `json:"nickname"`
	Avatar        string `json:"avatar,omitempty"`
	Country       string `json:"country"`
	Region        string `json:"region"`
	SkillLevel    int    `json:"skill_level"`
	Elo           int    `json:"elo"`
	EloWeekChange int    `json:"elo_week_change"`
	FaceitURL     string `json:"faceit_url"`
}

// PlayerLobby é a posição do jogador no lobby.
type PlayerLobby struct {
	Name     string `json:"name"`
	Position *int   `json:"position"`
	Players  int    `json:"players"`
}

// PeriodStats são as métricas de um período. Valores nil não existem na
// FACEIT (ex.: MVPs no lifetime).
type PeriodStats struct {
	Matches      int      `json:"matches"`
	WinRate      float64  `json:"win_rate"`
	KDRatio      float64  `json:"kd_ratio"`
	ADR          float64  `json:"adr"`
	HeadshotPct  float64  `json:"headshot_pct"`
	MVPsPerMatch *float64 `json:"mvps_per_match"`
}

// PlayerWeek são as métricas e a pontuação da semana em curso.
type PlayerWeek struct {
	PeriodStats
	Start     string    `json:"start"`
	End       string    `json:"end"`
	Wins      int       `json:"wins"`
	Score     *float64  `json:"score"`
	Breakdown []PartDoc `json:"breakdown"`
}

// PartDoc é o contributo de uma métrica para a pontuação.
type PartDoc struct {
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	PctOfBest int     `json:"pct_of_best"`
}

// EloPoint é o Elo de um jogador num dia (hora de Lisboa).
type EloPoint struct {
	Date string `json:"date"`
	Elo  int    `json:"elo"`
}

// MatchDoc é uma partida BO1 do jogador.
type MatchDoc struct {
	MatchID     string  `json:"match_id"`
	FaceitURL   string  `json:"faceit_url"`
	FinishedAt  string  `json:"finished_at"`
	Map         string  `json:"map"`
	MapImage    string  `json:"map_image,omitempty"`
	Rating      float64 `json:"rating"`
	Won         bool    `json:"won"`
	RoundsWon   int     `json:"rounds_won"`
	RoundsLost  int     `json:"rounds_lost"`
	Kills       int     `json:"kills"`
	Deaths      int     `json:"deaths"`
	Assists     int     `json:"assists"`
	KDRatio     float64 `json:"kd_ratio"`
	ADR         float64 `json:"adr"`
	HeadshotPct float64 `json:"headshot_pct"`
	MVPs        int     `json:"mvps"`
}

// State é o que tem de sobreviver entre execuções (o GitHub Actions não tem
// disco nem base de dados): Sheriffs coroados e histórico de Elo. É publicado
// com o site (state.json) e lido de lá na execução seguinte.
type State struct {
	Version int `json:"version"`
	// LastClosedWeek: segunda-feira da última semana fechada (AAAA-MM-DD).
	LastClosedWeek string       `json:"last_closed_week"`
	Sheriffs       []SheriffDoc `json:"sheriffs"`
	// Elo: histórico diário por player_id.
	Elo map[string][]EloPoint `json:"elo"`
}

// StateVersion é a versão atual do formato do State.
const StateVersion = 1
