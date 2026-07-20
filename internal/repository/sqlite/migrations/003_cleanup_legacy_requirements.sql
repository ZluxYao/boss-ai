UPDATE jobs
SET experience_text = ''
WHERE experience_text IN ('学历不限', '初中及以下', '初中', '中专', '高中', '大专', '本科', '硕士', '博士', '完工结', '日结', '周结', '月结')
   OR experience_text LIKE '%天/周'
   OR experience_text LIKE '%个月';

UPDATE jobs
SET education_text = ''
WHERE education_text IN ('完工结', '日结', '周结', '月结')
   OR education_text LIKE '%天/周'
   OR education_text LIKE '%个月';
