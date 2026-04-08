import { useState } from 'react'
import type { Finding, Report } from '../api/client'
import FindingCard from './FindingCard'

type Severity = Finding['severity'] | 'all'

const severityOrder = ['critical', 'high', 'medium', 'low', 'info']

export default function ReportView({ report, findings }: { report: Report; findings: Finding[] }) {
  const [severityFilter, setSeverityFilter] = useState<Severity>('all')
  const [owaspFilter, setOwaspFilter] = useState<string>('all')

  // Collect unique OWASP IDs present in this report
  const owaspIds = ['all', ...Array.from(new Set(findings.map(f => f.owasp_id).filter(Boolean))).sort()]

  const filtered = findings.filter(f => {
    const matchesSeverity = severityFilter === 'all' || f.severity === severityFilter
    const matchesOwasp = owaspFilter === 'all' || f.owasp_id === owaspFilter
    return matchesSeverity && matchesOwasp
  })
  const sorted = [...filtered].sort(
    (a, b) => severityOrder.indexOf(a.severity) - severityOrder.indexOf(b.severity)
  )

  const counts = [
    { label: 'Critical', key: 'total_critical' as const, color: 'text-red-400' },
    { label: 'High',     key: 'total_high' as const,     color: 'text-orange-400' },
    { label: 'Medium',   key: 'total_medium' as const,   color: 'text-yellow-400' },
    { label: 'Low',      key: 'total_low' as const,      color: 'text-blue-400' },
    { label: 'Info',     key: 'total_info' as const,      color: 'text-gray-400' },
  ]

  return (
    <div>
      {/* Summary bar */}
      <div className="grid grid-cols-5 gap-3 mb-6">
        {counts.map(({ label, key, color }) => (
          <button
            key={key}
            onClick={() => setSeverityFilter(label.toLowerCase() as Severity)}
            className={`bg-gray-800 rounded-lg p-3 text-center border-2 transition-colors ${
              severityFilter === label.toLowerCase() ? 'border-white/40' : 'border-transparent hover:border-white/20'
            }`}
          >
            <div className={`text-2xl font-bold ${color}`}>{report[key]}</div>
            <div className="text-xs text-gray-400 mt-0.5">{label}</div>
          </button>
        ))}
      </div>

      {/* Summary text */}
      <p className="text-gray-400 text-sm mb-4">{report.summary}</p>

      {/* Severity filter */}
      <div className="flex gap-2 mb-2 flex-wrap items-center">
        <span className="text-xs text-gray-500 uppercase tracking-wide mr-1">Severity</span>
        {(['all', ...severityOrder] as Severity[]).map(s => (
          <button
            key={s}
            onClick={() => setSeverityFilter(s)}
            className={`text-xs px-3 py-1 rounded-full border transition-colors ${
              severityFilter === s
                ? 'bg-white text-black border-white'
                : 'border-gray-600 text-gray-400 hover:border-gray-400'
            }`}
          >
            {s === 'all' ? `All (${findings.length})` : s}
          </button>
        ))}
      </div>

      {/* OWASP category filter */}
      {owaspIds.length > 1 && (
        <div className="flex gap-2 mb-4 flex-wrap items-center">
          <span className="text-xs text-gray-500 uppercase tracking-wide mr-1">OWASP</span>
          {owaspIds.map(id => (
            <button
              key={id}
              onClick={() => setOwaspFilter(id)}
              className={`text-xs px-3 py-1 rounded-full border transition-colors ${
                owaspFilter === id
                  ? 'bg-indigo-600 text-white border-indigo-600'
                  : 'border-gray-600 text-gray-400 hover:border-gray-400'
              }`}
            >
              {id === 'all' ? 'All' : id}
            </button>
          ))}
        </div>
      )}

      {/* Findings */}
      {sorted.length === 0 ? (
        <p className="text-gray-500 text-center py-8">No findings for this filter.</p>
      ) : (
        sorted.map(f => <FindingCard key={f.id} finding={f} />)
      )}
    </div>
  )
}
