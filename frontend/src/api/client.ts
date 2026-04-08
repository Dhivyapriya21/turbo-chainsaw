const BASE = '/api'

export interface Scan {
  id: number
  status: 'pending' | 'running' | 'done' | 'failed'
  target: string
  created_at: string
  updated_at: string
  findings?: Finding[]
  report?: Report
}

export interface Finding {
  id: number
  scan_id: number
  severity: 'critical' | 'high' | 'medium' | 'low' | 'info'
  category: string
  title: string
  description: string
  file_path: string
  line_number: number
  owasp_id: string
  cwe_id: string
  remediation: string
}

export interface Report {
  id: number
  scan_id: number
  summary: string
  total_critical: number
  total_high: number
  total_medium: number
  total_low: number
  total_info: number
  created_at: string
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || 'Request failed')
  }
  return res.json()
}

export const api = {
  createScan: (target: string) =>
    request<Scan>('/scans', { method: 'POST', body: JSON.stringify({ target }) }),

  listScans: () => request<Scan[]>('/scans'),

  getScan: (id: number) => request<Scan>(`/scans/${id}`),

  deleteScan: (id: number) => request<void>(`/scans/${id}`, { method: 'DELETE' }),

  getReport: (scanId: number) =>
    request<{ report: Report; findings: Finding[] }>(`/reports/${scanId}`),
}
