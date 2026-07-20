ALTER TABLE collection_items ADD COLUMN job_id TEXT REFERENCES jobs(id) ON DELETE SET NULL;

UPDATE collection_items
SET job_id = (
    SELECT jobs.id FROM jobs
    WHERE jobs.source_url = collection_items.source_url
    ORDER BY jobs.updated_at DESC LIMIT 1
)
WHERE job_id IS NULL;

CREATE INDEX IF NOT EXISTS idx_collection_items_job ON collection_items(task_id, job_id);

CREATE TABLE IF NOT EXISTS ai_tasks (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL DEFAULT '',
    source_task_ids_json TEXT NOT NULL DEFAULT '[]',
    config_json TEXT NOT NULL,
    preference TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    total_items INTEGER NOT NULL DEFAULT 0,
    completed_items INTEGER NOT NULL DEFAULT 0,
    failed_items INTEGER NOT NULL DEFAULT 0,
    current_job_title TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    started_at DATETIME,
    finished_at DATETIME,
    updated_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_tasks_created ON ai_tasks(created_at DESC);

CREATE TABLE IF NOT EXISTS ai_task_items (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL REFERENCES ai_tasks(id) ON DELETE CASCADE,
    job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending',
    retry_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    input_hash TEXT NOT NULL DEFAULT '',
    score INTEGER,
    recommendation TEXT NOT NULL DEFAULT '',
    technical_score INTEGER,
    experience_score INTEGER,
    salary_score INTEGER,
    direction_score INTEGER,
    risk_score INTEGER,
    summary TEXT NOT NULL DEFAULT '',
    evaluation TEXT NOT NULL DEFAULT '',
    strengths_json TEXT NOT NULL DEFAULT '[]',
    gaps_json TEXT NOT NULL DEFAULT '[]',
    risks_json TEXT NOT NULL DEFAULT '[]',
    advice TEXT NOT NULL DEFAULT '',
    evidence_json TEXT NOT NULL DEFAULT '[]',
    analyzed_at DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    UNIQUE(task_id, job_id)
);

CREATE INDEX IF NOT EXISTS idx_ai_task_items_queue ON ai_task_items(task_id, status, created_at);
CREATE INDEX IF NOT EXISTS idx_ai_task_items_result ON ai_task_items(task_id, recommendation, score DESC);

ALTER TABLE ai_analyses ADD COLUMN task_id TEXT NOT NULL DEFAULT '';
ALTER TABLE ai_analyses ADD COLUMN recommendation TEXT NOT NULL DEFAULT '';
ALTER TABLE ai_analyses ADD COLUMN technical_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE ai_analyses ADD COLUMN experience_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE ai_analyses ADD COLUMN salary_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE ai_analyses ADD COLUMN direction_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE ai_analyses ADD COLUMN risk_score INTEGER NOT NULL DEFAULT 0;
ALTER TABLE ai_analyses ADD COLUMN evaluation TEXT NOT NULL DEFAULT '';
ALTER TABLE ai_analyses ADD COLUMN gaps_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE ai_analyses ADD COLUMN advice TEXT NOT NULL DEFAULT '';
