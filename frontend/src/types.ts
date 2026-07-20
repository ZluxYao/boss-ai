export type TaskStatus = 'pending' | 'listing' | 'detail' | 'paused' | 'completed' | 'failed' | 'stopped'
export type JobStatus = 'new' | 'viewed' | 'shortlisted' | 'applied' | 'ignored'
export type PayStrategy = 'lower_bound' | 'upper_bound'

export interface SearchPlan {
  keyword: string
  city: string
  cityCode: string
  jobType: '' | 'full_time' | 'internship' | 'part_time'
  experience: string
  education: string
  minSalaryK?: number
  payUnit: '' | 'month_k' | 'day_cny'
  minPay?: number
  payStrategy: PayStrategy
  maxPages: number
  maxScanJobs: number
  maxJobs: number
  intervalMs: number
  filterProfile: string
}

export interface CollectionTask {
  id: string
  plan: SearchPlan
  status: TaskStatus
  currentPage: number
  scannedJobs: number
  collectedJobs: number
  pendingDetails: number
  completedDetails: number
  excludedDetails: number
  candidateJobs: number
  lastError: string
  workerId: string
  lastHeartbeat?: string
  retryCount: number
  retryAfter?: string
  createdAt: string
  updatedAt: string
}

export interface Analysis {
	jobId: string
	taskId?: string
  score: number
	recommendation: 'priority' | 'apply' | 'consider' | 'skip' | ''
	technicalScore: number
	experienceScore: number
	salaryScore: number
	directionScore: number
	riskScore: number
  summary: string
	evaluation: string
  strengths: string[]
	gaps: string[]
  risks: string[]
	advice: string
  evidence: string[]
  provider: string
  model: string
}

export type AITaskStatus = 'pending' | 'running' | 'paused' | 'completed' | 'failed' | 'stopped'
export type AIItemStatus = 'pending' | 'running' | 'completed' | 'failed'

export interface AITask {
  id: string
  name: string
  sourceTaskIds: string[]
  sourceTaskNames: string[]
  provider: string
  model: string
  preference: string
  status: AITaskStatus
  totalItems: number
  completedItems: number
  failedItems: number
  currentJobTitle: string
  lastError: string
  createdAt: string
  startedAt?: string
  finishedAt?: string
  updatedAt: string
}

export interface AITaskItem {
  id: string
  taskId: string
  job: Job
  status: AIItemStatus
  retryCount: number
  lastError: string
  result?: Analysis
}

export interface Job {
  id: string
  sourceUrl: string
  title: string
  companyName: string
  salaryText: string
  salaryMinK?: number
  salaryMaxK?: number
  payUnit: string
  payMin?: number
  payMax?: number
  city: string
  district: string
  jobType: string
  tags: string[]
  experienceText: string
  educationText: string
  internshipDays: string
  internshipTerm: string
  description: string
  status: JobStatus
  note: string
  updatedAt: string
  analysis?: Analysis
}

export interface JobPage {
  items: Job[]
  total: number
  page: number
  size: number
}

export interface AISettings {
  provider: 'openai' | 'anthropic' | ''
  baseUrl: string
  apiKey: string
  model: string
  preference: string
}

export interface CollectorStatus {
  online: boolean
  workerId: string
  currentUrl: string
  version: string
  lastHeartbeat?: string
}
