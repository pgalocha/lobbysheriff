// Gerado a partir de contracts/openapi/go-stats-api.yaml. NÃO EDITAR.
// Para regenerar: npm run gen:types (a CI falha se estiver desatualizado).
export interface paths {
    "/livez": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Liveness
         * @description Indica apenas que o processo está vivo. Não verifica o MySQL nem o Redis,
         *     para o Kubernetes não reiniciar a app quando uma dependência falha.
         */
        get: operations["getLiveness"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/readyz": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Readiness
         * @description Pronto para receber tráfego quando todas as dependências estão disponíveis.
         */
        get: operations["getReadiness"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/health": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        /**
         * Estado detalhado
         * @description Estado e latência de cada dependência. Os detalhes dos erros vão só para
         *     o log, para não expor hosts nem utilizadores.
         */
        get: operations["getHealth"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        /** @enum {string} */
        HealthStatus: "up" | "down";
        HealthCheck: {
            status: components["schemas"]["HealthStatus"];
            /**
             * Format: int64
             * @example 2
             */
            latency_ms: number;
        };
        HealthReport: {
            status: components["schemas"]["HealthStatus"];
            /**
             * @description Resultado por dependência (mysql, redis, …)
             * @example {
             *       "mysql": {
             *         "status": "up",
             *         "latency_ms": 3
             *       },
             *       "redis": {
             *         "status": "up",
             *         "latency_ms": 1
             *       }
             *     }
             */
            checks: {
                [key: string]: components["schemas"]["HealthCheck"];
            };
        };
        Error: {
            /**
             * @description Mensagem legível
             * @example pedido inválido
             */
            error: string;
            /** @description Detalhes da validação, quando o pedido não cumpre o contrato */
            details?: string[];
        };
        LobbyData: {
            /** @description true nos dados de exemplo (frontend/public/mock) */
            sample: boolean;
            /** Format: date-time */
            generated_at: string;
            lobby: components["schemas"]["LobbyInfo"];
            rules: components["schemas"]["LobbyRules"];
            week: components["schemas"]["LobbyWeek"];
            /** @description Ranking da semana em curso, já ordenado */
            ranking: components["schemas"]["RankingRow"][];
            /** @description Sheriffs coroados, do mais recente para o mais antigo */
            sheriffs: components["schemas"]["WeeklySheriff"][];
            /** @description Jogadores do lobby que não foram encontrados na FACEIT nesta atualização */
            missing?: string[];
        };
        LobbyInfo: {
            /** @example VILA REAL DINAMITOS */
            name: string;
        };
        LobbyRules: {
            /** @description Partidas BO1 mínimas na semana para pontuar */
            min_matches: number;
        };
        LobbyWeek: {
            /** @description Segunda-feira (hora de Lisboa) */
            start: string;
            /** @description Domingo (hora de Lisboa) */
            end: string;
            /**
             * Format: date-time
             * @description Domingo às 23:59 em Lisboa, quando a semana fecha
             */
            crowning_at: string;
            /** @description Partidas BO1 distintas jogadas por jogadores do lobby */
            matches: number;
        };
        RankingRow: {
            nickname: string;
            matches: number;
            wins: number;
            kd_ratio: number;
            adr: number;
            headshot_pct: number;
            mvps_per_match: number;
            /** @description 0-100; null abaixo do mínimo de partidas */
            score: number | null;
        };
        WeeklySheriff: {
            player_id: string;
            /** @description Nickname na semana em que venceu */
            nickname: string;
            week_start: string;
            week_end: string;
            score: number;
            matches: number;
        };
        PlayerData: {
            sample: boolean;
            /** Format: date-time */
            generated_at: string;
            player: components["schemas"]["PlayerProfile"];
            lobby: components["schemas"]["PlayerLobby"];
            week: components["schemas"]["PlayerWeek"];
            lifetime: components["schemas"]["PeriodStats"];
            /** @description Um ponto por dia (hora de Lisboa); a FACEIT não guarda este histórico */
            elo_history: components["schemas"]["EloPoint"][];
            /** @description Últimas partidas BO1 de matchmaking, da mais recente para a mais antiga */
            matches: components["schemas"]["PlayerMatch"][];
        };
        PlayerProfile: {
            player_id: string;
            nickname: string;
            avatar?: string;
            country: string;
            region: string;
            skill_level: number;
            elo: number;
            elo_week_change: number;
            faceit_url: string;
        };
        PlayerLobby: {
            name: string;
            /** @description null se ainda não pontua esta semana */
            position: number | null;
            players: number;
        };
        PeriodStats: {
            matches: number;
            win_rate: number;
            kd_ratio: number;
            adr: number;
            headshot_pct: number;
            /** @description null quando a FACEIT não o fornece (o lifetime não tem MVPs) */
            mvps_per_match: number | null;
        };
        /** @description Métricas da semana em curso (os campos de PeriodStats e a pontuação) */
        PlayerWeek: {
            start: string;
            end: string;
            matches: number;
            wins: number;
            win_rate: number;
            kd_ratio: number;
            adr: number;
            headshot_pct: number;
            mvps_per_match: number | null;
            score: number | null;
            breakdown: components["schemas"]["ScorePart"][];
        };
        /** @enum {string} */
        ScoreMetric: "kd_ratio" | "adr" | "headshot_pct" | "win_rate" | "mvps_per_match";
        ScorePart: {
            metric: components["schemas"]["ScoreMetric"];
            value: number;
            /** @description Valor em % do melhor do lobby nessa semana */
            pct_of_best: number;
        };
        EloPoint: {
            date: string;
            elo: number;
        };
        PlayerMatch: {
            match_id: string;
            /** @description Sala da partida na FACEIT */
            faceit_url: string;
            /** Format: date-time */
            finished_at: string;
            /** @example de_mirage */
            map: string;
            /** @description Imagem do mapa (CDN da FACEIT), quando conhecida */
            map_image?: string;
            /**
             * @description Rating 1.0 da HLTV, calculado a partir de kills, mortes, rondas e
             *     multi-kills (a FACEIT não fornece rating).
             */
            rating: number;
            won: boolean;
            rounds_won: number;
            rounds_lost: number;
            kills: number;
            deaths: number;
            assists: number;
            kd_ratio: number;
            adr: number;
            headshot_pct: number;
            mvps: number;
        };
    };
    responses: never;
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    getLiveness: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Processo vivo */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    getReadiness: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Todas as dependências disponíveis */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
            /** @description Pelo menos uma dependência indisponível */
            503: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "text/plain": string;
                };
            };
        };
    };
    getHealth: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            /** @description Todas as dependências disponíveis */
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HealthReport"];
                };
            };
            /** @description Pelo menos uma dependência indisponível */
            503: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HealthReport"];
                };
            };
        };
    };
}
