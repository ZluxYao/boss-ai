import dayjs from 'dayjs'
import type { CollectionTask, SearchPlan } from '../types'

export const educationOptions = [
  { value: '', label: '不限学历' }, { value: '初中及以下', label: '初中及以下' },
  { value: '中专/中技', label: '中专/中技' }, { value: '高中', label: '高中' },
  { value: '大专', label: '大专' }, { value: '本科', label: '本科' },
  { value: '硕士', label: '硕士' }, { value: '博士', label: '博士' },
]

export const experienceOptions = [
  { value: '', label: '不限经验' }, { value: '应届生', label: '应届生' },
  { value: '1年以内', label: '1年以内' }, { value: '1-3年', label: '1-3年' },
  { value: '3-5年', label: '3-5年' }, { value: '5-10年', label: '5-10年' },
  { value: '10年以上', label: '10年以上' },
]

export function jobTypeLabel(value: string) {
  return ({ internship: '实习', part_time: '兼职', full_time: '全职' } as Record<string, string>)[value] || '不限'
}

export function payUnitLabel(value: string) {
  return value === 'day_cny' ? '元/天' : value === 'month_k' ? 'K/月' : ''
}

export function salaryRuleLabel(plan: SearchPlan) {
  const minimum = plan.minPay || plan.minSalaryK || 0
  if (!minimum) return '薪资不限'
  const bound = plan.payStrategy === 'lower_bound' ? '最低档' : '最高档'
  return `${bound} ≥ ${minimum}${payUnitLabel(plan.payUnit)}`
}

export function taskPrimaryLabel(task: CollectionTask) {
  return [task.plan.keyword, task.plan.city].filter(Boolean).join(' · ')
}

export function taskSecondaryLabel(task: CollectionTask) {
  return [jobTypeLabel(task.plan.jobType), task.plan.experience || '经验不限', task.plan.education || '学历不限', salaryRuleLabel(task.plan)].join(' · ')
}

export function taskTimeLabel(task: CollectionTask) {
  return dayjs(task.createdAt).format('MM-DD HH:mm:ss')
}
