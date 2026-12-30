package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBReader interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// connectDatabase establishes and verifies a PostgreSQL connection pool.
func connectDatabase(ctx context.Context, password string) (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	isLocal := databaseURL == ""

	if isLocal {
		databaseURL = "host=127.0.0.1 port=5432 user=veto dbname=veto sslmode=disable"
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}

	if isLocal {
		config.ConnConfig.Password = password
	}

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

func fetchMapSummaries(ctx context.Context, db DBReader, teamID string) ([]MapSummary, error) {
	var summaries []MapSummary

	rows, err := db.Query(ctx, `
			SELECT
				g.map_name,
				COUNT(*) AS played,
				COUNT(*) FILTER (WHERE gt.won) AS wins,
				COUNT(*) FILTER (WHERE NOT gt.won) AS losses,
				100.0 * COUNT(*) FILTER (WHERE gt.won) / COUNT(*) AS win_rate
			FROM games g
			JOIN game_teams gt ON g.id = gt.game_id
			WHERE gt.team_id = $1
			GROUP BY g.map_name
			ORDER BY played DESC, g.map_name;
			`, teamID)

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var summary MapSummary
		err := rows.Scan(&summary.Name, &summary.Played,
			&summary.Wins, &summary.Losses, &summary.WinRate)
		if err != nil {
			return nil, err
		}

		summaries = append(summaries, summary)
	}

	return summaries, rows.Err()
}

func fetchVetoSummaries(ctx context.Context, db DBReader, teamID string) ([]VetoSummary, error) {
	var summaries []VetoSummary

	rows, err := db.Query(ctx, `
		WITH ranked_actions AS (
			SELECT
				draftable_name,
				LOWER(action_type) AS action_type,
				ROW_NUMBER() OVER (
					PARTITION BY series_id, LOWER(action_type)
					ORDER BY sequence_number::INTEGER
				) AS action_rank
			FROM draft_actions
			WHERE drafter_id = $1
			AND draftable_type = 'map'
		)
		SELECT
			draftable_name,
			COUNT(*) FILTER (WHERE action_type = 'pick') AS picks,
			COUNT(*) FILTER (WHERE action_type = 'ban') AS bans,
			COUNT(*) FILTER (
				WHERE action_type = 'ban' AND action_rank = 1
			) AS first_bans
		FROM ranked_actions
		GROUP BY draftable_name
		ORDER BY picks DESC, first_bans ASC, bans ASC, draftable_name ASC;
			`, teamID)

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var summary VetoSummary
		err := rows.Scan(&summary.Name, &summary.Picks,
			&summary.Bans, &summary.FirstBans)
		if err != nil {
			return nil, err
		}

		summaries = append(summaries, summary)
	}

	return summaries, rows.Err()
}

func fetchCompositionSummaries(ctx context.Context, db DBReader, teamID string) ([]CompositionSummary, error) {
	var summaries []CompositionSummary

	rows, err := db.Query(ctx, `
		WITH compositions AS (
			SELECT
				g.map_name,
				g.id,
				gt.won,
				ARRAY_AGG(gp.agent_name ORDER BY gp.agent_name) AS agents
			FROM games g
			JOIN game_teams gt ON g.id = gt.game_id
			JOIN game_players gp
				ON gp.game_id = g.id AND gp.team_id = gt.team_id
			WHERE gt.team_id = $1
			GROUP BY g.id, g.map_name, gt.won
			HAVING COUNT(*) = 5
			AND COUNT(DISTINCT gp.agent_name) = 5
			AND COUNT(*) FILTER (WHERE TRIM(gp.agent_name) = '') = 0
		)
		SELECT
			map_name,
			agents,
			COUNT(*) AS played,
			COUNT(*) FILTER (WHERE won) AS wins,
			COUNT(*) FILTER (WHERE NOT won) AS losses,
			100.0 * COUNT(*) FILTER (WHERE won) / COUNT(*) AS win_rate
		FROM compositions
		GROUP BY map_name, agents
		ORDER BY map_name, played DESC, agents;
			`, teamID)

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var summary CompositionSummary
		var agents []string
		err := rows.Scan(&summary.MapName, &agents,
			&summary.Played, &summary.Wins, &summary.Losses, &summary.WinRate)
		if err != nil {
			return nil, err
		}

		if len(agents) != 5 {
			return nil, fmt.Errorf("expected 5 agents, got %d", len(agents))
		}

		copy(summary.Agents[:], agents)
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

func fetchVetoCoverage(ctx context.Context, db DBReader, teamID string) (int, int, error) {
	var covered int
	var total int

	row := db.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE EXISTS (
				SELECT 1
				FROM draft_actions da
				WHERE da.series_id = st.series_id
				AND da.drafter_id = st.team_id
				AND da.draftable_type = 'map'
			)) AS covered,
			COUNT(*) AS total
		FROM series_teams st
		WHERE st.team_id = $1;
			`, teamID)

	err := row.Scan(&covered, &total)

	return covered, total, err

}

func fetchSeriesCoverage(ctx context.Context, db DBReader, teamID string) (int, int, error) {
	var unreliable int
	var total int
	err := db.QueryRow(ctx, `
		SELECT
			COUNT(*) AS total_series,
			COUNT(*) FILTER (
				WHERE NOT s.valid
				OR (
					SELECT COALESCE(SUM(st2.score), 0)
					FROM series_teams st2
					WHERE st2.series_id = s.id
				) <> (
					SELECT COUNT(*)
					FROM games g
					WHERE g.series_id = s.id
				)
			) AS unreliable_series
		FROM series s
		JOIN series_teams st ON s.id = st.series_id
		WHERE st.team_id = $1;
			`, teamID).Scan(&total, &unreliable)

	return unreliable, total, err
}

func fetchCoverageSummary(ctx context.Context, db DBReader, teamID string) (CoverageSummary, error) {
	var composition CoverageSummary
	err := db.QueryRow(ctx, `
		WITH series_coverage AS (
			SELECT
				COUNT(*) AS total_series,

				COUNT(*) FILTER (
					WHERE NOT s.valid
					OR (
						SELECT COALESCE(SUM(st2.score), 0)
						FROM series_teams st2
						WHERE st2.series_id = s.id
					) <> (
						SELECT COUNT(*)
						FROM games g
						WHERE g.series_id = s.id
					)
				) AS unreliable_series,

				COUNT(*) FILTER (
					WHERE EXISTS (
						SELECT 1
						FROM draft_actions da
						WHERE da.series_id = s.id
						AND da.drafter_id = st.team_id
						AND da.draftable_type = 'map'
					)
				) AS series_with_veto_data

			FROM series s
			JOIN series_teams st ON s.id = st.series_id
			WHERE st.team_id = $1
		),

		compositions AS (
			SELECT
				gt.game_id,
				COUNT(gp.player_id) AS player_count,
				COUNT(DISTINCT gp.agent_name) AS distinct_agents,
				COUNT(*) FILTER (
					WHERE TRIM(gp.agent_name) = ''
				) AS empty_agents
			FROM game_teams gt
			LEFT JOIN game_players gp
				ON gp.game_id = gt.game_id
				AND gp.team_id = gt.team_id
			WHERE gt.team_id = $1
			GROUP BY gt.game_id
		),

		map_coverage AS (
			SELECT
				COUNT(*) AS total_maps,
				COUNT(*) FILTER (
					WHERE player_count = 5
					AND distinct_agents = 5
					AND empty_agents = 0
				) AS maps_with_composition_data
			FROM compositions
		)

		SELECT
			s.total_series,
			s.unreliable_series,
			s.series_with_veto_data,
			m.total_maps,
			m.maps_with_composition_data
		FROM series_coverage s
		CROSS JOIN map_coverage m;
			`, teamID).Scan(&composition.TotalSeries, &composition.UnreliableSeries, &composition.SeriesWithVetoData,
		&composition.TotalMaps, &composition.MapsWithCompositionData)
	return composition, err
}
