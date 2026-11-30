// Formato dos dados mostrados pelo frontend. Vêm de ficheiros JSON estáticos
// gerados pelo `go-stats-api export` (services/go-stats-api/internal/export/
// types.go, que tem de ficar igual a este); mais tarde virão da API, com o
// mesmo formato (snake_case).

/** Linha do ranking semanal de um lobby. score é null abaixo do mínimo de partidas. */
export interface RankingRow {
  nickname: string
  matches: number
  wins: number
  kd_ratio: number
  adr: number
  headshot_pct: number
  mvps_per_match: number
  score: number | null
}

/** Sheriff coroado no fecho de uma semana (tabela weekly_sheriffs). */
export interface WeeklySheriff {
  nickname: string
  /** Segunda-feira da semana (AAAA-MM-DD). */
  week_start: string
  /** Domingo da semana (AAAA-MM-DD). */
  week_end: string
  score: number
  matches: number
}

export interface LobbyData {
  sample: boolean
  generated_at: string
  lobby: { name: string }
  rules: { min_matches: number }
  week: {
    start: string
    end: string
    /** Instante em que o cron de domingo fecha a semana e coroa o Sheriff. */
    crowning_at: string
    /** Partidas BO1 distintas jogadas pelo lobby nesta semana. */
    matches: number
  }
  ranking: RankingRow[]
  sheriffs: WeeklySheriff[]
  /** Nicks do lobby que não foram encontrados na FACEIT nesta execução. */
  missing?: string[]
}

export type MetricKey = 'kd_ratio' | 'adr' | 'headshot_pct' | 'win_rate' | 'mvps_per_match'

export interface PeriodStats {
  matches: number
  win_rate: number
  kd_ratio: number
  adr: number
  headshot_pct: number
  /** null quando a FACEIT não o fornece (o lifetime não tem MVPs). */
  mvps_per_match: number | null
}

export interface PlayerMatch {
  match_id?: string
  finished_at: string
  map: string
  won: boolean
  rounds_won: number
  rounds_lost: number
  kills: number
  deaths: number
  assists: number
  kd_ratio: number
  adr: number
  headshot_pct: number
  mvps: number
}

export interface PlayerData {
  sample: boolean
  generated_at: string
  player: {
    nickname: string
    avatar?: string
    country: string
    region: string
    skill_level: number
    elo: number
    elo_week_change: number
    faceit_url: string
  }
  lobby: { name: string; position: number | null; players: number }
  week: PeriodStats & {
    start: string
    end: string
    wins: number
    score: number | null
    /** Valor de cada métrica em % do melhor do lobby nessa semana. */
    breakdown: { metric: MetricKey; value: number; pct_of_best: number }[]
  }
  lifetime: PeriodStats
  elo_history: { date: string; elo: number }[]
  matches: PlayerMatch[]
}
