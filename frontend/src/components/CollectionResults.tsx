import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Checkbox, Empty, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, Tooltip, message } from 'antd'
import { DeleteOutlined, ReloadOutlined, RobotOutlined, SearchOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { api } from '../api/client'
import type { CollectionTask, Job, PayStrategy } from '../types'
import { educationOptions, jobTypeLabel, taskPrimaryLabel, taskSecondaryLabel, taskTimeLabel } from '../utils/collection'

const typeOptions = [
  { value: '', label: '全部类型' }, { value: 'full_time', label: '全职' },
  { value: 'internship', label: '实习' }, { value: 'part_time', label: '兼职' },
]

export function CollectionResults({ onCreated }: { onCreated: () => void }) {
  const [sourceTaskIds, setSourceTaskIds] = useState<string[]>([])
  const [keyword, setKeyword] = useState('')
  const [jobType, setJobType] = useState('')
  const [education, setEducation] = useState('')
  const [payUnit, setPayUnit] = useState('')
  const [payStrategy, setPayStrategy] = useState<PayStrategy>('upper_bound')
  const [minPay, setMinPay] = useState<number | null>(null)
  const [maxPay, setMaxPay] = useState<number | null>(null)
  const [selected, setSelected] = useState<React.Key[]>([])
  const [page, setPage] = useState(1)
  const [createOpen, setCreateOpen] = useState(false)
  const [taskName, setTaskName] = useState('')
  const queryClient = useQueryClient()
  const tasks = useQuery({ queryKey: ['tasks'], queryFn: api.tasks })

  const params = useMemo(() => {
    const value = new URLSearchParams({ page: String(page), pageSize: '100', keyword, jobType, education, payUnit, payStrategy })
    sourceTaskIds.forEach((id) => value.append('collectionTaskId', id))
    if (minPay !== null) value.set('minPay', String(minPay))
    if (maxPay !== null) value.set('maxPay', String(maxPay))
    return value
  }, [sourceTaskIds, keyword, jobType, education, payUnit, payStrategy, minPay, maxPay, page])
  const jobs = useQuery({
    queryKey: ['collection-results', params.toString()], queryFn: () => api.jobs(params), enabled: sourceTaskIds.length > 0,
  })
  const create = useMutation({
    mutationFn: () => api.createAITask({ name: taskName, sourceTaskIds, jobIds: selected.map(String) }),
    onSuccess: () => {
      message.success(`AI 分析任务已创建，共 ${selected.length} 个去重岗位`)
      setCreateOpen(false); setSelected([]); setTaskName('')
      queryClient.invalidateQueries({ queryKey: ['ai-tasks'] })
      onCreated()
    },
    onError: (error: Error) => message.error(error.message),
  })
  const removeTask = useMutation({
    mutationFn: api.deleteTask,
    onSuccess: (_value, taskID) => {
      setSourceTaskIds((values) => values.filter((id) => id !== taskID))
      setSelected([])
      message.success('采集批次已删除')
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
      queryClient.invalidateQueries({ queryKey: ['collection-results'] })
    },
    onError: (error: Error) => message.error(error.message),
  })
  const removeResult = useMutation({
    mutationFn: (jobID: string) => api.deleteCollectionResult(jobID, sourceTaskIds),
    onSuccess: (_value, jobID) => {
      setSelected((values) => values.filter((id) => String(id) !== jobID))
      message.success('已从当前采集结果中移除')
      queryClient.invalidateQueries({ queryKey: ['collection-results'] })
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
    onError: (error: Error) => message.error(error.message),
  })

  const columns: ColumnsType<Job> = [
    { title: '岗位', dataIndex: 'title', width: 220, ellipsis: true },
    { title: '公司', dataIndex: 'companyName', width: 160, ellipsis: true },
    { title: '薪资', dataIndex: 'salaryText', width: 125, render: (value) => <span className="salary-text">{value || '未注明'}</span> },
    { title: '地点', width: 120, render: (_, item) => `${item.city}${item.district ? ` · ${item.district}` : ''}` || '-' },
    { title: '类型', dataIndex: 'jobType', width: 85, render: (value) => <Tag>{jobTypeLabel(value)}</Tag> },
    { title: '要求', render: (_, item) => requirements(item), ellipsis: true },
    {
      title: '', width: 52, fixed: 'right', render: (_, item) => <Popconfirm
        title="移除这条采集结果？"
        description={`会从当前选择的 ${sourceTaskIds.length} 个采集批次移除，岗位库和 AI 结果会保留。`}
        okText="移除" cancelText="取消" onConfirm={() => removeResult.mutate(item.id)}>
        <Tooltip title="移除结果"><Button type="text" danger icon={<DeleteOutlined />} /></Tooltip>
      </Popconfirm>,
    },
  ]

  const toggleTask = (taskID: string, checked: boolean) => {
    setSourceTaskIds((values) => checked ? [...values, taskID] : values.filter((id) => id !== taskID))
    setSelected([])
    setPage(1)
  }

  const refresh = () => Promise.all([tasks.refetch(), sourceTaskIds.length ? jobs.refetch() : Promise.resolve()])

  return <div className="workspace-page collection-results-page">
    <div className="page-heading">
      <div><h2>采集结果</h2><span>左侧选择一个或多个采集批次，同一岗位自动去重</span></div>
      <Space>
        <Tooltip title="刷新"><Button icon={<ReloadOutlined />} loading={tasks.isFetching || jobs.isFetching} onClick={refresh} /></Tooltip>
        <Button type="primary" icon={<RobotOutlined />} disabled={!selected.length} onClick={() => setCreateOpen(true)}>创建 AI 分析 ({selected.length})</Button>
      </Space>
    </div>

    <div className="collection-results-layout">
      <aside className="source-task-panel">
        <div className="source-task-heading"><strong>采集批次</strong><span>已选 {sourceTaskIds.length}</span></div>
        <div className="source-task-list">
          {tasks.data?.length ? tasks.data.map((task) => <SourceTaskRow key={task.id} task={task}
            checked={sourceTaskIds.includes(task.id)} onToggle={(checked) => toggleTask(task.id, checked)}
            onDelete={() => removeTask.mutate(task.id)} />) : <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无采集任务" />}
        </div>
      </aside>

      <section className="collection-results-main">
        <div className="selected-source-summary">
          {sourceTaskIds.length ? <><strong>{sourceTaskIds.length}</strong><span>个批次 · {jobs.data?.total || 0} 个去重岗位</span></> : <span>从左侧勾选采集批次</span>}
        </div>
        <div className="result-filter-bar">
          <Input prefix={<SearchOutlined />} value={keyword} placeholder="岗位、公司或 JD" allowClear onChange={(event) => { setKeyword(event.target.value); setPage(1) }} />
          <Select value={jobType} options={typeOptions} onChange={(value) => { setJobType(value); setPayUnit(value === 'full_time' ? 'month_k' : value === 'internship' ? 'day_cny' : ''); setPage(1) }} />
          <Select value={education} options={educationOptions} onChange={(value) => { setEducation(value); setPage(1) }} />
          <Select value={payUnit} placeholder="薪资单位" options={[{ value: '', label: '全部单位' }, { value: 'month_k', label: '月薪 K' }, { value: 'day_cny', label: '元/天' }, { value: 'unknown', label: '未知/面议' }]} onChange={setPayUnit} />
          <Select value={payStrategy} options={[{ value: 'lower_bound', label: '最低档 ≥ 门槛' }, { value: 'upper_bound', label: '最高档 ≥ 门槛' }]} onChange={setPayStrategy} />
          <Space.Compact><InputNumber min={0} value={minPay} onChange={setMinPay} placeholder="门槛" /><InputNumber min={0} value={maxPay} onChange={setMaxPay} placeholder="范围上限" /></Space.Compact>
        </div>
        <Table<Job> rowKey="id" size="middle" loading={jobs.isLoading} columns={columns} dataSource={sourceTaskIds.length ? jobs.data?.items || [] : []}
          rowSelection={{ selectedRowKeys: selected, preserveSelectedRowKeys: true, onChange: setSelected }} scroll={{ x: 1050 }}
          locale={{ emptyText: sourceTaskIds.length ? '没有符合条件的岗位' : '请从左侧选择采集批次' }}
          pagination={{ current: page, pageSize: 100, total: jobs.data?.total || 0, showSizeChanger: false, onChange: setPage }} />
      </section>
    </div>

    <Modal title="创建 AI 分析任务" open={createOpen} okText="开始分析" cancelText="取消" confirmLoading={create.isPending}
      onOk={() => create.mutate()} onCancel={() => setCreateOpen(false)}>
      <div className="create-ai-summary"><strong>{selected.length}</strong><span>个岗位</span><small>来自 {sourceTaskIds.length} 个采集结果，已按岗位去重</small></div>
      <label className="field-label">任务名称</label>
      <Input value={taskName} onChange={(event) => setTaskName(event.target.value)} placeholder="留空则按创建时间命名" />
    </Modal>
  </div>
}

function SourceTaskRow({ task, checked, onToggle, onDelete }: { task: CollectionTask; checked: boolean; onToggle: (checked: boolean) => void; onDelete: () => void }) {
  return <div className={`source-task-item${checked ? ' selected' : ''}`}>
    <Checkbox checked={checked} onChange={(event) => onToggle(event.target.checked)}>
      <span className="source-task-copy">
        <strong>{taskPrimaryLabel(task)}</strong>
        <span>{taskSecondaryLabel(task)}</span>
        <small>{taskTimeLabel(task)} · {task.collectedJobs} 个岗位</small>
      </span>
    </Checkbox>
    <Popconfirm title="删除这个采集批次？" description="批次结果会删除；岗位库和 AI 结果会保留。" okText="删除" cancelText="取消" onConfirm={onDelete}>
      <Tooltip title="删除批次"><Button type="text" danger icon={<DeleteOutlined />} /></Tooltip>
    </Popconfirm>
  </div>
}

function requirements(item: Job) { return [...new Set([item.internshipDays, item.internshipTerm, item.experienceText, item.educationText].filter(Boolean))].join(' · ') || '-' }
