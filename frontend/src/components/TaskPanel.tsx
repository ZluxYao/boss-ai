import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Form, Input, InputNumber, Popconfirm, Select, Space, Table, Tag, Tooltip, message } from 'antd'
import { DeleteOutlined, PauseOutlined, PlayCircleOutlined, StopOutlined, GlobalOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import { api } from '../api/client'
import type { CollectionTask, SearchPlan, TaskStatus } from '../types'
import { educationOptions, experienceOptions, jobTypeLabel, salaryRuleLabel } from '../utils/collection'

const taskLabels: Record<TaskStatus, { text: string; color: string }> = {
  pending: { text: '等待执行', color: 'default' },
  listing: { text: '采集列表', color: 'processing' },
  detail: { text: '补全详情', color: 'cyan' },
  paused: { text: '已暂停', color: 'warning' },
  completed: { text: '已完成', color: 'success' },
  failed: { text: '失败', color: 'error' },
  stopped: { text: '已停止', color: 'default' },
}

const initialPlan: SearchPlan = {
  keyword: '', city: '', cityCode: '', jobType: '', experience: '', education: '', payUnit: 'month_k', payStrategy: 'lower_bound',
  maxPages: 100, maxScanJobs: 200, maxJobs: 30, intervalMs: 1000, filterProfile: '',
}

export function TaskPanel() {
  const [form] = Form.useForm<SearchPlan>()
  const [expanded, setExpanded] = useState(true)
  const payUnit = Form.useWatch('payUnit', form)
  const queryClient = useQueryClient()
  const tasks = useQuery({ queryKey: ['tasks'], queryFn: api.tasks, refetchInterval: 3000 })

  const create = useMutation({
    mutationFn: api.createTask,
    onSuccess: async ({ task }) => {
      message.success('采集任务已创建')
      setExpanded(false)
      await api.taskAction(task.id, 'open-browser')
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
    onError: (error: Error) => message.error(error.message),
  })
  const action = useMutation({
    mutationFn: ({ id, name }: { id: string; name: 'pause' | 'resume' | 'stop' | 'open-browser' }) => api.taskAction(id, name),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['tasks'] }),
    onError: (error: Error) => message.error(error.message),
  })
  const remove = useMutation({
    mutationFn: api.deleteTask,
    onSuccess: () => {
      message.success('采集任务和对应采集结果已删除')
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
      queryClient.invalidateQueries({ queryKey: ['collection-results'] })
    },
    onError: (error: Error) => message.error(error.message),
  })

  const columns = [
    { title: '关键词', dataIndex: ['plan', 'keyword'], width: 170 },
    { title: '类型', dataIndex: ['plan', 'jobType'], width: 80, render: jobTypeLabel },
    { title: '城市', dataIndex: ['plan', 'city'], width: 100, render: (value: string) => value || '不限' },
    { title: '薪资规则', width: 150, render: (_: unknown, task: CollectionTask) => salaryRuleLabel(task.plan) },
    { title: '状态', dataIndex: 'status', width: 110, render: (status: TaskStatus) => <Tag color={taskLabels[status].color}>{taskLabels[status].text}</Tag> },
    { title: '进度', width: 440, render: (_: unknown, task: CollectionTask) => `已扫描 ${Math.max(task.scannedJobs || 0, task.candidateJobs)}/${task.plan.maxScanJobs} · 通过 ${task.collectedJobs}/${task.plan.maxJobs} · 第 ${task.currentPage} 页 · 已检查 ${task.completedDetails + task.excludedDetails}/${task.candidateJobs} · 排除 ${task.excludedDetails}` },
    { title: 'Worker', width: 110, render: (_: unknown, task: CollectionTask) => ['completed', 'stopped', 'failed'].includes(task.status)
      ? <Tag>{task.workerId ? '已连接' : '未连接'}</Tag>
      : task.lastHeartbeat && dayjs().diff(dayjs(task.lastHeartbeat), 'second') < 15 ? <Tag color="success">在线</Tag> : <Tag color="error">离线</Tag> },
    { title: '异常', dataIndex: 'lastError', ellipsis: true, render: (value: string) => value || '-' },
    {
      title: '操作', width: 185, fixed: 'right' as const, render: (_: unknown, task: CollectionTask) => <Space size={2}>
        <Tooltip title="打开 BOSS 工作页"><Button type="text" icon={<GlobalOutlined />} onClick={() => action.mutate({ id: task.id, name: 'open-browser' })} /></Tooltip>
        {task.status === 'paused'
          ? <Tooltip title="继续"><Button type="text" icon={<PlayCircleOutlined />} onClick={() => action.mutate({ id: task.id, name: 'resume' })} /></Tooltip>
          : <Tooltip title="暂停"><Button type="text" icon={<PauseOutlined />} disabled={!['pending', 'listing', 'detail'].includes(task.status)} onClick={() => action.mutate({ id: task.id, name: 'pause' })} /></Tooltip>}
        <Tooltip title="停止"><Button type="text" danger icon={<StopOutlined />} disabled={['completed', 'stopped'].includes(task.status)} onClick={() => action.mutate({ id: task.id, name: 'stop' })} /></Tooltip>
        <Popconfirm title="删除这次采集任务？" description="同时删除该批次的采集结果；岗位库和 AI 结果会保留。" okText="删除" cancelText="取消" onConfirm={() => remove.mutate(task.id)}>
          <Tooltip title="删除"><Button type="text" danger icon={<DeleteOutlined />} /></Tooltip>
        </Popconfirm>
      </Space>,
    },
  ]

  return <div className="workspace-page">
    <div className="page-heading">
      <div><h2>采集任务</h2><span>Browser Worker</span></div>
      <Space>
        <Tooltip title="刷新"><Button icon={<ReloadOutlined />} loading={tasks.isFetching} onClick={() => tasks.refetch()} /></Tooltip>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setExpanded((value) => !value)}>新建任务</Button>
      </Space>
    </div>
    {expanded && <Form<SearchPlan> className="task-form" form={form} layout="vertical" initialValues={initialPlan} onFinish={(value) => create.mutate(value)}>
      <div className="task-form-grid">
        <Form.Item name="keyword" label="岗位关键词" rules={[{ required: true, message: '请输入岗位关键词' }]}><Input placeholder="Go 后端开发" /></Form.Item>
        <Form.Item name="jobType" label="求职类型"><Select options={[{ value: '', label: '不限' }, { value: 'internship', label: '实习' }, { value: 'full_time', label: '全职' }, { value: 'part_time', label: '兼职' }]} onChange={(value) => {
          if (value === 'internship' || value === 'part_time') form.setFieldsValue({ payUnit: 'day_cny', minPay: undefined })
          if (value === 'full_time') form.setFieldsValue({ payUnit: 'month_k', minPay: undefined })
        }} /></Form.Item>
        <Form.Item name="city" label="城市"><Input placeholder="上海" /></Form.Item>
        <Form.Item name="cityCode" label="BOSS 城市代码"><Input placeholder="101020100" /></Form.Item>
        <Form.Item name="experience" label="工作经验"><Select options={experienceOptions} /></Form.Item>
        <Form.Item name="education" label="学历要求"><Select options={educationOptions} /></Form.Item>
        <Form.Item name="payUnit" label="薪资单位"><Select options={[{ value: 'month_k', label: '月薪 K' }, { value: 'day_cny', label: '元/天' }, { value: '', label: '不限制' }]} /></Form.Item>
        <Form.Item name="payStrategy" label="达标规则"><Select options={[{ value: 'lower_bound', label: '最低档 ≥ 门槛' }, { value: 'upper_bound', label: '最高档 ≥ 门槛' }]} /></Form.Item>
        <Form.Item name="minPay" label={payUnit === 'day_cny' ? '日薪门槛' : '月薪门槛'}><InputNumber min={0} max={payUnit === 'day_cny' ? 5000 : 500} addonAfter={payUnit === 'day_cny' ? '元/天' : 'K'} /></Form.Item>
        <Form.Item name="maxScanJobs" label="最多扫描岗位"><InputNumber min={1} max={5000} /></Form.Item>
        <Form.Item name="maxJobs" label="目标岗位数" dependencies={['maxScanJobs']} rules={[({ getFieldValue }) => ({ validator(_, value) { return !value || value <= getFieldValue('maxScanJobs') ? Promise.resolve() : Promise.reject(new Error('不能超过最多扫描岗位数')) } })]}><InputNumber min={1} max={2000} /></Form.Item>
        <Form.Item name="intervalMs" label="页面间隔"><Select options={[{ value: 1000, label: '1 秒' }, { value: 2000, label: '2 秒' }, { value: 2500, label: '2.5 秒' }, { value: 4000, label: '4 秒' }, { value: 6000, label: '6 秒' }]} /></Form.Item>
        <Form.Item className="submit-item" label=" "><Button type="primary" htmlType="submit" loading={create.isPending} icon={<PlayCircleOutlined />}>开始采集</Button></Form.Item>
      </div>
    </Form>}
    <Table rowKey="id" size="middle" loading={tasks.isLoading} columns={columns} dataSource={tasks.data || []} pagination={false} scroll={{ x: 1470 }} />
  </div>
}
