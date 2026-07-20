ALTER TABLE jobs ADD COLUMN pay_unit TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN pay_min INTEGER;
ALTER TABLE jobs ADD COLUMN pay_max INTEGER;
ALTER TABLE jobs ADD COLUMN job_type TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN tags_json TEXT NOT NULL DEFAULT '[]';
ALTER TABLE jobs ADD COLUMN internship_days TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN internship_term TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_jobs_type ON jobs(job_type, city, status);

UPDATE jobs SET job_type = CASE
    WHEN title LIKE '%兼职%' THEN 'part_time'
    WHEN title LIKE '%实习%' THEN 'internship'
    ELSE 'full_time'
END WHERE job_type = '';

CREATE TABLE IF NOT EXISTS collector_workers (
    id TEXT PRIMARY KEY,
    current_url TEXT NOT NULL DEFAULT '',
    version TEXT NOT NULL DEFAULT '',
    last_heartbeat DATETIME NOT NULL
);
