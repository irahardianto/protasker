ALTER TABLE tasks ADD COLUMN list_id TEXT;

CREATE TABLE task_tags (
    task_id TEXT REFERENCES tasks(id),
    tag_id TEXT,
    PRIMARY KEY (task_id, tag_id)
);