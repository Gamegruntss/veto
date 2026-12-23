CREATE TABLE IF NOT EXISTS teams (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS series_teams (
    series_id TEXT REFERENCES series(id),
    team_id TEXT REFERENCES teams(id),
    score INTEGER NOT NULL,

    PRIMARY KEY (series_id, team_id)
);