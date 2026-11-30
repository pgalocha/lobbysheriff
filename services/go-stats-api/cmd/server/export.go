package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/buildinfo"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/config"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/export"
	"github.com/pgalocha/lobbysheriff/services/go-stats-api/internal/sheriff"
)

// exportTimeout limita uma execução do export (cerca de 4 pedidos por
// jogador, com rate limit e retries).
const exportTimeout = 5 * time.Minute

// runFACEITCommand corre os subcomandos que só usam a FACEIT e devolve o
// código de saída.
func runFACEITCommand(cmd string, args []string, logger *slog.Logger) int {
	cfg, err := config.LoadFACEIT()
	if err != nil {
		logger.Error("configuração inválida", "error", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "faceit":
		err = runFACEIT(ctx, cfg, args, os.Stdout)
	case "export":
		err = runExport(ctx, cfg, args, logger, os.Stderr)
	}
	if err != nil {
		logger.Error(cmd+" falhou", "error", err)
		return 1
	}
	return 0
}

// runExport gera os JSON do site a partir da FACEIT real.
func runExport(ctx context.Context, cfg config.FACEIT, args []string, logger *slog.Logger, usage io.Writer) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(usage)
	lobbyPath := fs.String("lobby", "", "ficheiro do lobby (ex.: config/lobby.json)")
	statePath := fs.String("state", "", "state.json da execução anterior; vazio = primeira execução")
	outDir := fs.String("out", "", "pasta onde escrever lobby.json, players/ e state.json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *lobbyPath == "" || *outDir == "" || fs.NArg() > 0 {
		return errors.New("uso: export -lobby <ficheiro> -out <pasta> [-state <state.json>]")
	}

	lobby, err := export.LoadLobby(*lobbyPath)
	if err != nil {
		return err
	}
	var prev *export.State
	if *statePath != "" {
		if prev, err = export.LoadState(*statePath); err != nil {
			return fmt.Errorf("state anterior: %w", err)
		}
	} else {
		logger.Warn("sem state anterior: primeira execução, a galeria começa vazia")
	}

	c, err := newFACEITClient(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, exportTimeout)
	defer cancel()

	res, err := export.Run(ctx, c, lobby, prev, time.Now(), sheriff.DefaultRules)
	if err != nil {
		return err
	}
	for _, w := range res.Warnings {
		logger.Warn("aviso do export", "detail", w)
	}
	if err := export.Write(*outDir, res); err != nil {
		return fmt.Errorf("escrever %s: %w", *outDir, err)
	}

	attrs := []any{
		"version", buildinfo.String(),
		"lobby", lobby.Name,
		"players", len(res.Players),
		"missing", len(res.Lobby.Missing),
		"week", res.Lobby.Week.Start,
		"week_matches", res.Lobby.Week.Matches,
		"sheriffs", len(res.State.Sheriffs),
	}
	if prev != nil && len(res.State.Sheriffs) > len(prev.Sheriffs) {
		s := res.State.Sheriffs[len(res.State.Sheriffs)-1]
		attrs = append(attrs, "crowned", s.Nickname, "crowned_week", s.WeekStart, "crowned_score", s.Score)
	}
	logger.Info("export concluído", attrs...)
	return nil
}
