CREATE TABLE IF NOT EXISTS game_players (
    game_id TEXT NOT NULL,
    team_id TEXT NOT NULL,
    player_id TEXT NOT NULL,
    player_name TEXT NOT NULL,
    agent_id TEXT NOT NULL,
    agent_name TEXT NOT NULL,

    PRIMARY KEY (game_id, player_id),

    FOREIGN KEY (game_id, team_id)
        REFERENCES game_teams(game_id, team_id)
);