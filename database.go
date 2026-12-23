package main

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// connectDatabase establishes and verifies a PostgreSQL connection pool.
func connectDatabase(ctx context.Context, password string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(
		"host=127.0.0.1 port=5432 user=veto dbname=veto sslmode=disable",
	)
	if err != nil {
		return nil, err
	}

	config.ConnConfig.Password = password

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

func saveSeries(ctx context.Context, tx pgx.Tx, seriesID string, state SeriesState) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO series (id, valid, finished)
        VALUES ($1, $2, $3)
        ON CONFLICT (id) DO UPDATE SET
            valid = EXCLUDED.valid,
            finished = EXCLUDED.finished,
            fetched_at = NOW()
    `, seriesID, state.Valid, state.Finished)

	return err
}

func saveSeriesTeams(ctx context.Context, tx pgx.Tx, seriesID string, teams []GameTeam) error {

	for _, team := range teams {
		_, err := tx.Exec(ctx, `
        INSERT INTO teams (id, name)
		VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name;
    `, team.ID, team.Name)

		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
        INSERT INTO series_teams (series_id, team_id, score)
		VALUES ($1, $2, $3)
		ON CONFLICT (series_id, team_id) DO UPDATE SET
			score = EXCLUDED.score;
		`, seriesID, team.ID, team.Score)

		if err != nil {
			return err
		}
	}

	return nil
}

func saveGames(ctx context.Context, tx pgx.Tx, seriesID string, games []Game) error {
	for _, game := range games {
		mapName := normalizeMapName(game.Map.Name)
		mapName = strings.ToUpper(mapName[:1]) + mapName[1:]
		_, err := tx.Exec(ctx, `INSERT INTO games
			(id, series_id, map_name, sequence_number, finished)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			series_id = EXCLUDED.series_id,
			map_name = EXCLUDED.map_name,
			sequence_number = EXCLUDED.sequence_number,
			finished = EXCLUDED.finished;`, game.ID, seriesID, mapName, game.SequenceNumber, game.Finished)

		if err != nil {
			return err
		}

		for _, team := range game.Teams {
			_, err = tx.Exec(ctx, `
			INSERT INTO game_teams (game_id, team_id, score, won)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (game_id, team_id) DO UPDATE SET
				score = EXCLUDED.score,
				won = EXCLUDED.won;
			`, game.ID, team.ID, team.Score, team.Won)

			if err != nil {
				return err
			}
			for _, player := range team.Players {
				_, err = tx.Exec(ctx, `
				INSERT INTO game_players (
					game_id, team_id, player_id,
					player_name, agent_id, agent_name
				)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (game_id, player_id) DO UPDATE SET
					team_id = EXCLUDED.team_id,
					player_name = EXCLUDED.player_name,
					agent_id = EXCLUDED.agent_id,
					agent_name = EXCLUDED.agent_name;
				`, game.ID, team.ID, player.ID, player.Username, player.Agent.ID, player.Agent.Name)

				if err != nil {
					return err
				}
			}
		}

	}

	return nil
}

func saveDraftActions(ctx context.Context, tx pgx.Tx, seriesID string, actions []DraftActions) error {
	for _, action := range actions {
		_, err := tx.Exec(ctx, `
		INSERT INTO draft_actions (
			id, series_id, sequence_number, action_type,
			draftable_name, draftable_type, drafter_id, drafter_type
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (series_id, id) DO UPDATE SET
			sequence_number = EXCLUDED.sequence_number,
			action_type = EXCLUDED.action_type,
			draftable_name = EXCLUDED.draftable_name,
			draftable_type = EXCLUDED.draftable_type,
			drafter_id = EXCLUDED.drafter_id,
			drafter_type = EXCLUDED.drafter_type;
			`, action.ID, seriesID, action.SequenceNumber, action.Type,
			normalizeMapName(action.Maps.Name), action.Maps.Type, action.Teams.ID, action.Teams.Type)

		if err != nil {
			return err
		}
	}

	return nil
}

func saveSeriesData(ctx context.Context, db *pgxpool.Pool, seriesID string, state SeriesState) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	if err := saveSeries(ctx, tx, seriesID, state); err != nil {
		return err
	}

	if err := saveSeriesTeams(ctx, tx, seriesID, state.Teams); err != nil {
		return err
	}

	if err := saveGames(ctx, tx, seriesID, state.Games); err != nil {
		return err
	}

	if err := saveDraftActions(ctx, tx, seriesID, state.Draft); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
