CREATE TABLE IF NOT EXISTS games (
    id TEXT PRIMARY KEY,
    series_id TEXT NOT NULL REFERENCES series(id),
    map_name TEXT NOT NULL,
    sequence_number INTEGER NOT NULL,
    finished BOOLEAN NOT NULL
);

CREATE TABLE IF NOT EXISTS game_teams (
    game_id TEXT REFERENCES games(id),
    team_id TEXT REFERENCES teams(id),
    score INTEGER NOT NULL,
    won BOOLEAN NOT NULL,

    PRIMARY KEY (game_id, team_id)
);