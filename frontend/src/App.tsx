import { useState } from 'react'
import { ConfigProvider, Layout, Menu, Button, Badge, Tooltip, message } from 'antd'
import { DatabaseOutlined, GlobalOutlined, RadarChartOutlined, ReloadOutlined, SettingOutlined, UnorderedListOutlined, RobotOutlined } from '@ant-design/icons'
import { useMutation, useQuery } from '@tanstack/react-query'
import zhCN from 'antd/locale/zh_CN'
import { api } from './api/client'
import { TaskPanel } from './components/TaskPanel'
import { JobTable } from './components/JobTable'
import { AISettingsDrawer } from './components/AISettingsDrawer'
import { CollectionResults } from './components/CollectionResults'
import { AITaskPanel } from './components/AITaskPanel'
import { PageErrorBoundary } from './components/PageErrorBoundary'
import './styles.css'

const requiredCollectorVersion = '0.5.4'

function App() {
  const [section, setSection] = useState('tasks')
  const [settingsOpen, setSettingsOpen] = useState(false)
  const health = useQuery({ queryKey: ['health'], queryFn: api.health, refetchInterval: 5000, retry: false })
  const collector = useQuery({ queryKey: ['collector-status'], queryFn: api.collectorStatus, refetchInterval: 5000, retry: false })
  const openWeb = useMutation({
    mutationFn: api.openWebApp,
    onError: (error: Error) => message.error(error.message),
  })

  const refreshConnections = () => Promise.all([health.refetch(), collector.refetch()])
  const collectorNeedsUpdate = Boolean(collector.data?.online && collector.data.version && collector.data.version !== requiredCollectorVersion)

  return <ConfigProvider locale={zhCN} theme={{ token: { colorPrimary: '#0f766e', borderRadius: 5, colorBgLayout: '#f4f6f8' } }}>
    <Layout className="app-shell">
      <header className="app-header">
        <div className="brand-block"><img className="brand-mark" src="/boss-ai-logo.svg" alt="" /><div><strong>Boss AI</strong><span>岗位工作台</span></div></div>
        <div className="header-actions">
          <Badge status={health.isSuccess ? 'success' : 'error'} text={health.isSuccess ? '本地服务在线' : '本地服务离线'} />
          <Badge status={collectorNeedsUpdate ? 'warning' : collector.data?.online ? 'success' : 'error'}
            text={collectorNeedsUpdate ? `油猴需更新 v${collector.data?.version} → v${requiredCollectorVersion}` : collector.data?.online ? `油猴在线${collector.data.version ? ` v${collector.data.version}` : ''}` : '油猴离线'} />
          <Tooltip title="刷新连接状态"><Button type="text" loading={health.isFetching || collector.isFetching} icon={<ReloadOutlined />} onClick={refreshConnections} /></Tooltip>
          <Tooltip title="打开网页版"><Button type="text" loading={openWeb.isPending} icon={<GlobalOutlined />} onClick={() => openWeb.mutate()} /></Tooltip>
          <Tooltip title="设置"><Button type="text" icon={<SettingOutlined />} onClick={() => setSettingsOpen(true)} /></Tooltip>
        </div>
      </header>
      <Layout>
        <aside className="app-sidebar">
          <Menu mode="inline" selectedKeys={[section]} onSelect={({ key }) => setSection(key)} items={[
            { key: 'tasks', icon: <RadarChartOutlined />, label: '采集任务' },
            { key: 'jobs', icon: <DatabaseOutlined />, label: '岗位库' },
            { key: 'results', icon: <UnorderedListOutlined />, label: '采集结果' },
            { key: 'ai-tasks', icon: <RobotOutlined />, label: 'AI 分析任务' },
          ]} />
        </aside>
        <main className="app-content">
          <PageErrorBoundary key={section}>
            {section === 'tasks' && <TaskPanel />}
            {section === 'jobs' && <JobTable />}
            {section === 'results' && <CollectionResults onCreated={() => setSection('ai-tasks')} />}
            {section === 'ai-tasks' && <AITaskPanel />}
          </PageErrorBoundary>
        </main>
      </Layout>
      <AISettingsDrawer open={settingsOpen} onClose={() => setSettingsOpen(false)} />
    </Layout>
  </ConfigProvider>
}

export default App
