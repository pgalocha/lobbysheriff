// Tipos dos dados mostrados pelo frontend, gerados a partir do contrato
// (contracts/openapi/go-stats-api.yaml → src/contract.gen.ts). Nunca definir
// estes tipos à mão: mudar o contrato e correr `npm run gen:types`.
//
// Os JSON vêm do `go-stats-api export`, que é validado contra os mesmos
// schemas nos testes do Go; mais tarde virão da API, com o mesmo formato.
import type { components } from './contract.gen'

type Schemas = components['schemas']

export type LobbyData = Schemas['LobbyData']
export type RankingRow = Schemas['RankingRow']
/** Sheriff coroado no fecho de uma semana (tabela weekly_sheriffs). */
export type WeeklySheriff = Schemas['WeeklySheriff']
export type PlayerData = Schemas['PlayerData']
export type PeriodStats = Schemas['PeriodStats']
export type PlayerMatch = Schemas['PlayerMatch']
export type MetricKey = Schemas['ScoreMetric']
