import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Drawer, Input, InputNumber, Modal, Select, Space, Table, Tag, Tooltip, message } from 'antd'
import { ExportOutlined, ReloadOutlined, SearchOutlined, StarOutlined, StopOutlined, SwapOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { api } from '../api/client'
import type { Job, JobStatus } from '../types'
import { educationOptions } from '../utils/collection'

const statusOptions = [
  { value: '', label: '全部状态' }, { value: 'new', label: '新岗位' }, { value: 'shortlisted', label: '已收藏' },
  { value: 'applied', label: '已投递' }, { value: 'ignored', label: '已忽略' },
]

export function JobTable() {
  const [keyword, setKeyword] = useState('')
  const [city, setCity] = useState('')
  const [status, setStatus] = useState('')
  const [jobType, setJobType] = useState('')
  const [education, setEducation] = useState('')
  const [payUnit, setPayUnit] = useState('')
  const [minPay, setMinPay] = useState<number | null>(null)
  const [maxPay, setMaxPay] = useState<number | null>(null)
  const [page, setPage] = useState(1)
  const [selected, setSelected] = useState<React.Key[]>([])
  const [detail, setDetail] = useState<Job | null>(null)
  const [note, setNote] = useState('')
  const [compareOpen, setCompareOpen] = useState(false)
  const queryClient = useQueryClient()

  const params = useMemo(() => {
    const value = new URLSearchParams({ page: String(page), pageSize: '30', keyword, city, status, jobType, education, payUnit })
    if (minPay !== null) value.set('minPay', String(minPay))
    if (maxPay !== null) value.set('maxPay', String(maxPay))
    return value
  }, [page, keyword, city, status, jobType, education, payUnit, minPay, maxPay])
  const jobs = useQuery({ queryKey: ['jobs', params.toString()], queryFn: () => api.jobs(params) })
  const update = useMutation({
    mutationFn: ({ id, status, note }: { id: string; status: JobStatus; note: string }) => api.updateJob(id, status, note),
    onSuccess: () => { message.success('岗位已更新'); queryClient.invalidateQueries({ queryKey: ['jobs'] }) },
    onError: (error: Error) => message.error(error.message),
  })
  const compared = (jobs.data?.items || []).filter((item) => selected.includes(item.id)).slice(0, 5)

  const openDetail = (item: Job) => { setDetail(item); setNote(item.note || '') }
  const columns: ColumnsType<Job> = [
    { title: '岗位', dataIndex: 'title', width: 220, ellipsis: true, render: (value, item) => <button className="link-button" onClick={() => openDetail(item)}>{value}</button> },
    { title: '公司', dataIndex: 'companyName', width: 160, ellipsis: true },
    { title: '薪资', dataIndex: 'salaryText', width: 125, render: (value) => <span className="salary-text">{value || '未注明'}</span> },
    { title: '地点', width: 130, render: (_, item) => `${item.city}${item.district ? ` · ${item.district}` : ''}` || '-' },
    { title: '类型', dataIndex: 'jobType', width: 85, render: (value) => <Tag>{jobTypeLabel(value)}</Tag> },
    { title: '要求', width: 210, render: (_, item) => jobRequirements(item) },
    { title: 'AI', width: 180, sorter: (a, b) => (a.analysis?.score || -1) - (b.analysis?.score || -1), render: (_, item) => item.analysis ? <Tooltip title={item.analysis.evaluation || item.analysis.summary}><Space size={2}>{recommendationTag(item.analysis.recommendation)}<Tag>{item.analysis.score}</Tag></Space></Tooltip> : <span className="muted">未分析</span> },
    { title: '状态', dataIndex: 'status', width: 100, render: (value) => <Tag>{statusOptions.find((item) => item.value === value)?.label || value}</Tag> },
    { title: '操作', width: 145, fixed: 'right', render: (_, item) => <Space size={0}>
      <Tooltip title="收藏"><Button type="text" icon={<StarOutlined />} onClick={() => update.mutate({ id: item.id, status: 'shortlisted', note: item.note })} /></Tooltip>
      <Tooltip title="忽略"><Button type="text" icon={<StopOutlined />} onClick={() => update.mutate({ id: item.id, status: 'ignored', note: item.note })} /></Tooltip>
      <Tooltip title="打开原岗位"><Button type="text" icon={<ExportOutlined />} onClick={() => window.open(item.sourceUrl, '_blank')} /></Tooltip>
    </Space> },
  ]

  return <div className="workspace-page">
    <div className="page-heading"><div><h2>岗位库</h2><span>{jobs.data?.total || 0} 个全局去重岗位</span></div>
      <Tooltip title="刷新"><Button icon={<ReloadOutlined />} loading={jobs.isFetching} onClick={() => jobs.refetch()} /></Tooltip>
    </div>
    <div className="job-filter-bar">
      <Input prefix={<SearchOutlined />} value={keyword} onChange={(event) => { setKeyword(event.target.value); setPage(1) }} placeholder="岗位、公司或 JD" allowClear />
      <Input value={city} onChange={(event) => { setCity(event.target.value); setPage(1) }} placeholder="城市" allowClear />
      <Select value={jobType} onChange={(value) => { setJobType(value); setPayUnit(value === 'full_time' ? 'month_k' : value === 'internship' ? 'day_cny' : ''); setPage(1) }} options={[{ value: '', label: '全部类型' }, { value: 'internship', label: '实习' }, { value: 'full_time', label: '全职' }, { value: 'part_time', label: '兼职' }]} />
      <Select value={education} onChange={(value) => { setEducation(value); setPage(1) }} options={educationOptions} />
      <Select value={payUnit} onChange={setPayUnit} options={[{ value: '', label: '全部薪资单位' }, { value: 'month_k', label: '月薪 K' }, { value: 'day_cny', label: '元/天' }, { value: 'unknown', label: '薪资未知/面议' }]} />
      <Space.Compact><InputNumber value={minPay} onChange={setMinPay} min={0} placeholder="最低" /><InputNumber value={maxPay} onChange={setMaxPay} min={0} placeholder="最高" /></Space.Compact>
      <Select value={status} onChange={(value) => { setStatus(value); setPage(1) }} options={statusOptions} />
      <Button icon={<SwapOutlined />} disabled={selected.length < 2 || selected.length > 5} onClick={() => setCompareOpen(true)}>对比 ({selected.length})</Button>
    </div>
    <Table<Job> rowKey="id" size="middle" loading={jobs.isLoading} columns={columns} dataSource={jobs.data?.items || []}
      rowSelection={{ selectedRowKeys: selected, onChange: setSelected }} scroll={{ x: 1300 }}
      pagination={{ current: page, pageSize: 30, total: jobs.data?.total || 0, showSizeChanger: false, onChange: setPage }} />

    <Drawer title={detail?.title} width={700} open={Boolean(detail)} onClose={() => setDetail(null)}>
      {detail && <div className="job-detail">
        <div className="detail-meta"><strong>{detail.companyName}</strong><span>{detail.salaryText}</span><span>{detail.city} {detail.district}</span><span>{jobTypeLabel(detail.jobType)}</span><span>{jobRequirements(detail)}</span></div>
        {detail.tags?.length > 0 && <div className="job-tags">{detail.tags.map((tag) => <Tag key={tag}>{tag}</Tag>)}</div>}
        {detail.analysis && <section className="analysis-band"><div className="score">{detail.analysis.score}</div><div>{recommendationTag(detail.analysis.recommendation)}<strong>{detail.analysis.summary}</strong><p>{detail.analysis.evaluation}</p></div></section>}
        <h3>岗位描述</h3><p className="job-description">{detail.description || '尚未采集岗位详情'}</p>
        <h3>我的备注</h3><Input.TextArea rows={3} value={note} onChange={(event) => setNote(event.target.value)} placeholder="记录投递判断、联系情况等" />
        <Button className="note-save" type="primary" loading={update.isPending} onClick={() => update.mutate({ id: detail.id, status: detail.status, note })}>保存备注</Button>
      </div>}
    </Drawer>
    <Modal title="岗位横向对比" width={1100} open={compareOpen} footer={null} onCancel={() => setCompareOpen(false)}>
      <div className="comparison-grid" style={{ gridTemplateColumns: `140px repeat(${compared.length}, minmax(170px, 1fr))` }}>
        <strong>岗位</strong>{compared.map((item) => <strong key={item.id}>{item.title}</strong>)}
        <span>公司</span>{compared.map((item) => <span key={item.id}>{item.companyName}</span>)}
        <span>薪资</span>{compared.map((item) => <span key={item.id}>{item.salaryText}</span>)}
        <span>地点</span>{compared.map((item) => <span key={item.id}>{item.city} {item.district}</span>)}
        <span>要求</span>{compared.map((item) => <span key={item.id}>{jobRequirements(item)}</span>)}
        <span>AI 评分</span>{compared.map((item) => <span key={item.id}>{item.analysis?.score ?? '未分析'}</span>)}
        <span>评价</span>{compared.map((item) => <span key={item.id}>{item.analysis?.evaluation || item.analysis?.summary || '-'}</span>)}
        <span>建议</span>{compared.map((item) => <span key={item.id}>{item.analysis?.advice || '-'}</span>)}
      </div>
    </Modal>
  </div>
}

function jobTypeLabel(value: string) { return ({ internship: '实习', part_time: '兼职', full_time: '全职' } as Record<string, string>)[value] || '未分类' }
function jobRequirements(item: Job) { return [...new Set([item.internshipDays, item.internshipTerm, item.experienceText, item.educationText].filter(Boolean))].join(' · ') || '-' }
function recommendationTag(value: string) { const meta = ({ priority: ['优先', 'success'], apply: ['建议', 'processing'], consider: ['考虑', 'warning'], skip: ['跳过', 'error'] } as Record<string, [string, string]>)[value] || ['分析', 'default']; return <Tag color={meta[1]}>{meta[0]}</Tag> }
