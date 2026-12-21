export interface Subject {
  id: string
  first_name: string
  last_name: string | null
  title: string | null
  city: string | null
  state: string | null
  phone_number: string | null
  email: string | null
  overview: string | null
}

export interface Highlight {
  id: string
  content: string
  sort: number
}

export interface Skill {
  id: string
  name: string
  category: string | null
  sort: number
}

export interface Employer {
  id: string
  name: string
  city: string | null
  state: string | null
  started_at: string | null
  ended_at: string | null
  is_current: boolean
  highlights: Highlight[]
}

export interface Education {
  id: string
  name: string
  city: string | null
  state: string | null
  major_degree: string | null
  earned_major_degree: boolean
  minor_degree: string | null
  earned_minor_degree: boolean
  started_at: string | null
  ended_at: string | null
  is_current: boolean
  highlights: Highlight[]
}

export function formatMonth(iso: string | null): string {
  if (!iso) return 'Present'
  return new Date(iso).toLocaleDateString('en-US', { month: 'short', year: 'numeric', timeZone: 'UTC' })
}

export function dateRange(item: { started_at: string | null, ended_at: string | null }): string {
  return `${formatMonth(item.started_at)} – ${formatMonth(item.ended_at)}`
}

export function placeOf(item: { city: string | null, state: string | null }): string {
  return [item.city, item.state].filter(Boolean).join(', ')
}
