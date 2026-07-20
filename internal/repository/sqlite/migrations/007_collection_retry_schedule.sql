ALTER TABLE collection_tasks ADD COLUMN retry_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE collection_tasks ADD COLUMN retry_after DATETIME;

UPDATE collection_tasks
SET status = CASE
      WHEN EXISTS (SELECT 1 FROM collection_items WHERE collection_items.task_id = collection_tasks.id) THEN 'detail'
      ELSE 'listing'
    END,
    stage_before_pause = '',
    retry_count = 1,
    retry_after = datetime(CURRENT_TIMESTAMP, '+3 seconds'),
    last_error = '等待本地自动重试：' || last_error,
    updated_at = CURRENT_TIMESTAMP
WHERE status = 'paused'
  AND (last_error LIKE '检测到%验证%' OR last_error LIKE '%验证码%');
