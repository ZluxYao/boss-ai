UPDATE collection_items
SET status = 'pending', updated_at = CURRENT_TIMESTAMP
WHERE status = 'processing';

UPDATE collection_tasks
SET status = 'paused',
    stage_before_pause = 'detail',
    last_error = '检测到未完成的岗位详情，请更新油猴脚本后继续',
    updated_at = CURRENT_TIMESTAMP
WHERE status = 'completed'
  AND EXISTS (
    SELECT 1 FROM collection_items
    WHERE collection_items.task_id = collection_tasks.id
      AND collection_items.status IN ('pending', 'processing')
  );
