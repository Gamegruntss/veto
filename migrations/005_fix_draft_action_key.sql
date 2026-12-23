ALTER TABLE draft_actions
DROP CONSTRAINT draft_actions_pkey;

ALTER TABLE draft_actions
ADD PRIMARY KEY (series_id, id);