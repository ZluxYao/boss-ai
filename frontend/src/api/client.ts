import type { AISettings, AITask, AITaskItem, CollectionTask, CollectorStatus, JobPage, JobStatus, SearchPlan } from '../types'

const fallbackOrigins = [17890, 17891, 17892, 17893, 17894].map((port) => `http://127.0.0.1:${port}`)
let activeOrigin = ''

function apiOrigins() {
  const wailsBase = (window as unknown as { _wails?: { flags?: { apiBaseURL?: string } } })._wails?.flags?.apiBaseURL
  const isLocalAPIPage = (location.hostname === '127.0.0.1' || location.hostname === 'localhost')
    && /^1789[0-4]$/.test(location.port)
  return [...new Set([activeOrigin, wailsBase || '', isLocalAPIPage ? location.origin : '', ...fallbackOrigins].filter(Boolean))]
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let connectionError: Error | null = null
  for (const origin of apiOrigins()) {
    let response: Response
    try {
      response = await fetch(`${origin}/api/v1${path}`, {
        ...init,
        headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
      })
    } catch (error) {
      connectionError = error instanceof Error ? error : new Error(String(error))
      continue
    }
    if (!response.ok) {
      const body = await response.json().catch(() => ({}))
      throw new Error(body.error || `请求失败 (${response.status})`)
    }
    activeOrigin = origin
    if (response.status === 204) return undefined as T
    return response.json() as Promise<T>
  }
  throw new Error(connectionError ? `无法连接本地服务：${connectionError.message}` : '无法连接本地服务')
}

export const api = {
  health: () => request<{ status: string }>('/health'),
  openWebApp: () => request<void>('/app/open-web', { method: 'POST' }),
  collectorToken: () => request<{ token: string }>('/settings/collector'),
  collectorStatus: () => request<CollectorStatus>('/collector/status'),
  tasks: () => request<CollectionTask[]>('/collection-tasks'),
  createTask: (plan: SearchPlan) => request<{ task: CollectionTask; startUrl: string }>('/collection-tasks', {
    method: 'POST', body: JSON.stringify(plan),
  }),
  taskAction: (id: string, action: 'pause' | 'resume' | 'stop' | 'open-browser') =>
    request<void>(`/collection-tasks/${id}/${action}`, { method: 'POST' }),
  deleteTask: (id: string) => request<void>(`/collection-tasks/${id}`, { method: 'DELETE' }),
  jobs: (params: URLSearchParams) => request<JobPage>(`/jobs?${params}`),
  deleteCollectionResult: (jobId: string, taskIds: string[]) => {
    const params = new URLSearchParams()
    taskIds.forEach((id) => params.append('collectionTaskId', id))
    return request<void>(`/collection-results/${jobId}?${params}`, { method: 'DELETE' })
  },
  updateJob: (id: string, status: JobStatus, note = '') => request<void>(`/jobs/${id}`, {
    method: 'PATCH', body: JSON.stringify({ status, note }),
  }),
  aiSettings: () => request<{ settings?: AISettings; hasApiKey?: boolean } | AISettings>('/ai/settings'),
  saveAISettings: (settings: AISettings) => request<void>('/ai/settings', {
    method: 'PUT', body: JSON.stringify(settings),
  }),
  testAI: (settings: AISettings) => request<{ status: string }>('/ai/test', { method: 'POST', body: JSON.stringify(settings) }),
  analyze: (jobIds: string[]) => request<{ results: Array<{ jobId: string; error?: string }> }>('/ai/analyze', {
    method: 'POST', body: JSON.stringify({ jobIds }),
  }),
  aiTasks: () => request<AITask[]>('/ai/tasks'),
  createAITask: (body: { name: string; sourceTaskIds: string[]; jobIds: string[] }) => request<AITask>('/ai/tasks', {
    method: 'POST', body: JSON.stringify(body),
  }),
  aiTaskItems: (id: string) => request<AITaskItem[]>(`/ai/tasks/${id}/items`),
  aiTaskAction: (id: string, action: 'pause' | 'resume' | 'stop' | 'retry') => request<void>(`/ai/tasks/${id}/${action}`, { method: 'POST' }),
  deleteAITask: (id: string) => request<void>(`/ai/tasks/${id}`, { method: 'DELETE' }),
}
