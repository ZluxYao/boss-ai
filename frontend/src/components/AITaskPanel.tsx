import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Drawer, Popconfirm, Progress, Space, Table, Tag, Tooltip, message } from 'antd'
import { DeleteOutlined, EyeOutlined, PauseOutlined, PlayCircleOutlined, RedoOutlined, ReloadOutlined, StopOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import dayjs from 'dayjs'
import { api } from '../api/client'
import type { AIItemStatus, AITask, AITaskItem, AITaskStatus } from '../types'

const statusMeta: Record<AITaskStatus, { text: string; color: string }> = {
  pending: { text: '等待执行', color: 'default' }, running: { text: '分析中', color: 'processing' },
  paused: { text: '已暂停', color: 'warning' }, completed: { text: '已完成', color: 'success' },
  failed: { text: '部分失败', color: 'error' }, stopped: { text: '已终止', color: 'default' },
}
const itemStatus: Record<AIItemStatus, string> = { pending: '等待', running: '分析中', completed: '完成', failed: '失败' }

export function AITaskPanel() {
  const [activeID, setActiveID] = useState('')
  const [detail, setDetail] = useState<AITaskItem | null>(null)
  const queryClient = useQueryClient()
  const tasks = useQuery({ queryKey: ['ai-tasks'], queryFn: api.aiTasks, refetchInterval: 2000 })
  useEffect(() => { if (!activeID && tasks.data?.length) setActiveID(tasks.data[0].id) }, [activeID, tasks.data])
  const items = useQuery({ queryKey: ['ai-task-items', activeID], queryFn: () => api.aiTaskItems(activeID), enabled: Boolean(activeID), refetchInterval: 2500 })
  const action = useMutation({
    mutationFn: ({ id, action }: { id: string; action: 'pause' | 'resume' | 'stop' | 'retry' }) => api.aiTaskAction(id, action),
    onSuccess: () => { queryClient.invalidateQueries({ queryKey: ['ai-tasks'] }); queryClient.invalidateQueries({ queryKey: ['ai-task-items', activeID] }) },
    onError: (error: Error) => message.error(error.message),
  })
  const remove = useMutation({
    mutationFn: api.deleteAITask,
    onSuccess: () => { setActiveID(''); queryClient.invalidateQueries({ queryKey: ['ai-tasks'] }); queryClient.invalidateQueries({ queryKey: ['jobs'] }) },
    onError: (error: Error) => message.error(error.message),
  })
  const active = tasks.data?.find((task) => task.id === activeID)
  const refresh = () => Promise.all([tasks.refetch(), activeID ? items.refetch() : Promise.resolve()])

  const taskColumns: ColumnsType<AITask> = [
    { title: '任务', dataIndex: 'name', width: 210, ellipsis: true, render: (value, task) => <button className="link-button" onClick={() => setActiveID(task.id)}>{value}</button> },
    { title: '采集来源', width: 210, ellipsis: true, render: (_, task) => sourceTaskLabel(task) },
    { title: '状态', dataIndex: 'status', width: 100, render: (value: AITaskStatus) => taskStatusTag(value) },
    { title: '进度', width: 190, render: (_, task) => <Progress size="small" percent={task.totalItems ? Math.round((task.completedItems + task.failedItems) / task.totalItems * 100) : 0} format={() => `${task.completedItems}/${task.totalItems}`} /> },
    { title: '模型', dataIndex: 'model', width: 150, ellipsis: true },
    { title: '创建时间', dataIndex: 'createdAt', width: 145, render: (value) => dayjs(value).format('MM-DD HH:mm') },
    { title: '操作', width: 180, fixed: 'right', render: (_, task) => <TaskActions task={task} mutate={(name) => action.mutate({ id: task.id, action: name })} onDelete={() => remove.mutate(task.id)} /> },
  ]
  const itemColumns: ColumnsType<AITaskItem> = [
    { title: '岗位', dataIndex: ['job', 'title'], width: 220, ellipsis: true, render: (value, item) => <button className="link-button" onClick={() => setDetail(item)}>{value}</button> },
    { title: '公司', dataIndex: ['job', 'companyName'], width: 150, ellipsis: true },
    { title: '薪资', dataIndex: ['job', 'salaryText'], width: 120, render: (value) => <span className="salary-text">{value}</span> },
    { title: '推荐', width: 100, render: (_, item) => item.result ? recommendationTag(item.result.recommendation) : '-' },
    { title: '总分', width: 75, sorter: (a, b) => (a.result?.score || -1) - (b.result?.score || -1), render: (_, item) => item.result?.score ?? '-' },
    { title: '评价', ellipsis: true, render: (_, item) => item.result?.evaluation || item.result?.summary || item.lastError || '-' },
    { title: '状态', dataIndex: 'status', width: 85, render: (value: AIItemStatus) => <Tag color={value === 'failed' ? 'error' : value === 'completed' ? 'success' : 'default'}>{itemStatus[value]}</Tag> },
    { title: '', width: 48, render: (_, item) => <Tooltip title="查看详情"><Button type="text" icon={<EyeOutlined />} onClick={() => setDetail(item)} /></Tooltip> },
  ]

  return <div className="workspace-page">
    <div className="page-heading"><div><h2>AI 分析任务</h2><span>每次分析独立保存，可暂停、恢复、终止和删除</span></div>
      <Tooltip title="刷新"><Button icon={<ReloadOutlined />} loading={tasks.isFetching || items.isFetching} onClick={refresh} /></Tooltip>
    </div>
    <Table<AITask> rowKey="id" size="middle" loading={tasks.isLoading} columns={taskColumns} dataSource={tasks.data || []} pagination={false} scroll={{ x: 1100 }} rowClassName={(task) => task.id === activeID ? 'active-row' : ''} />
    {active && <section className="ai-results-section">
      <div className="result-heading"><div><h3>{active.name}</h3><span>{active.currentJobTitle ? `正在分析：${active.currentJobTitle}` : `${active.completedItems} 完成 · ${active.failedItems} 失败 · 共 ${active.totalItems}`}</span></div><Tag>{active.provider} / {active.model}</Tag></div>
      <Table<AITaskItem> rowKey="id" size="middle" loading={items.isLoading} columns={itemColumns} dataSource={items.data || []} pagination={{ pageSize: 50, showSizeChanger: false }} scroll={{ x: 1000 }} />
    </section>}
    <AnalysisDrawer item={detail} onClose={() => setDetail(null)} />
  </div>
}

function TaskActions({ task, mutate, onDelete }: { task: AITask; mutate: (action: 'pause' | 'resume' | 'stop' | 'retry') => void; onDelete: () => void }) {
  return <Space size={0}>
    {task.status === 'running' && <Tooltip title="暂停"><Button type="text" icon={<PauseOutlined />} onClick={() => mutate('pause')} /></Tooltip>}
    {task.status === 'paused' && <Tooltip title="继续"><Button type="text" icon={<PlayCircleOutlined />} onClick={() => mutate('resume')} /></Tooltip>}
    {task.failedItems > 0 && <Tooltip title="重试失败项"><Button type="text" icon={<RedoOutlined />} onClick={() => mutate('retry')} /></Tooltip>}
    {['pending', 'running', 'paused'].includes(task.status) && <Tooltip title="终止"><Button type="text" danger icon={<StopOutlined />} onClick={() => mutate('stop')} /></Tooltip>}
    <Popconfirm title="删除这个分析任务？" description="只删除本次任务和结果，不会删除岗位与采集数据。" onConfirm={onDelete}>
      <Tooltip title="删除"><Button type="text" danger icon={<DeleteOutlined />} /></Tooltip>
    </Popconfirm>
  </Space>
}

function AnalysisDrawer({ item, onClose }: { item: AITaskItem | null; onClose: () => void }) {
  const result = item?.result
  return <Drawer title={item?.job.title || '分析详情'} width={720} open={Boolean(item)} onClose={onClose}>
    {item && <div className="analysis-detail">
      <div className="detail-meta"><strong>{item.job.companyName}</strong><span>{item.job.salaryText}</span><span>{item.job.city} {item.job.district}</span></div>
      {result ? <>
        <div className="analysis-title-row"><div className="large-score">{result.score}</div><div>{recommendationTag(result.recommendation)}<h3>{result.summary}</h3></div></div>
        <section><h4>评价</h4><p>{result.evaluation}</p></section>
        <div className="dimension-grid"><Score label="技术" value={result.technicalScore} /><Score label="经验" value={result.experienceScore} /><Score label="薪资" value={result.salaryScore} /><Score label="方向" value={result.directionScore} /><Score label="风险" value={result.riskScore} risk /></div>
        <ResultList title="优势" values={result.strengths} /><ResultList title="差距" values={result.gaps} /><ResultList title="风险" values={result.risks} />
        <section><h4>投递建议</h4><p>{result.advice}</p></section>
        <ResultList title="JD 证据" values={result.evidence} />
        <section><h4>我的备注</h4><p>{item.job.note || '暂无备注'}</p></section>
      </> : <div className="empty-analysis">{item.lastError || '该岗位尚未完成分析'}</div>}
    </div>}
  </Drawer>
}

function Score({ label, value, risk = false }: { label: string; value: number; risk?: boolean }) { return <div><span>{label}</span><strong className={risk && value >= 60 ? 'risk-score' : ''}>{value}</strong></div> }
function ResultList({ title, values }: { title: string; values: string[] }) { return <section><h4>{title}</h4>{values?.length ? <ul>{values.map((value, index) => <li key={`${value}-${index}`}>{value}</li>)}</ul> : <p className="muted">无</p>}</section> }
function sourceTaskLabel(task: AITask) {
  const names = task.sourceTaskNames || []
  if (names.length) return names.join('、')
  const count = task.sourceTaskIds?.length || 0
  return count ? `原 ${count} 个采集任务已删除` : '无采集来源'
}
function taskStatusTag(value: AITaskStatus) {
  const meta = statusMeta[value] || { text: value || '未知', color: 'default' }
  return <Tag color={meta.color}>{meta.text}</Tag>
}
function recommendationTag(value: string) { const meta = ({ priority: ['优先投递', 'success'], apply: ['建议投递', 'processing'], consider: ['考虑', 'warning'], skip: ['跳过', 'error'] } as Record<string, [string, string]>)[value] || ['未评级', 'default']; return <Tag color={meta[1]}>{meta[0]}</Tag> }
