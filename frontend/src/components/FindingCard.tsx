import type { Finding } from '../api/client'

const severityStyles: Record<string, string> = {
  critical: 'bg-red-900 border-red-500 text-red-200',
  high:     'bg-orange-900 border-orange-500 text-orange-200',
  medium:   'bg-yellow-900 border-yellow-500 text-yellow-200',
  low:      'bg-blue-900 border-blue-500 text-blue-200',
  info:     'bg-gray-800 border-gray-500 text-gray-300',
}

const severityBadge: Record<string, string> = {
  critical: 'bg-red-600 text-white',
  high:     'bg-orange-500 text-white',
  medium:   'bg-yellow-500 text-black',
  low:      'bg-blue-500 text-white',
  info:     'bg-gray-500 text-white',
}

export default function FindingCard({ finding }: { finding: Finding }) {
  const style = severityStyles[finding.severity] ?? severityStyles.info
  const badge = severityBadge[finding.severity] ?? severityBadge.info

  return (
    <div className={`border rounded-lg p-4 mb-3 ${style}`}>
      <div className="flex items-start justify-between gap-3">
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-1">
            <span className={`text-xs font-bold px-2 py-0.5 rounded uppercase ${badge}`}>
              {finding.severity}
            </span>
            <span className="text-xs text-gray-400 uppercase tracking-wide">
              {finding.category}
            </span>
          </div>
          <h3 className="font-semibold text-white">{finding.title}</h3>
          <p className="text-sm mt-1 opacity-90">{finding.description}</p>

          {finding.file_path && (
            <p className="text-xs mt-2 font-mono opacity-70">
              {finding.file_path}{finding.line_number ? `:${finding.line_number}` : ''}
            </p>
          )}

          <div className="flex gap-3 mt-2">
            {finding.owasp_id && (
              <span className="text-xs bg-black/30 px-2 py-0.5 rounded font-mono">
                {finding.owasp_id}
              </span>
            )}
            {finding.cwe_id && (
              <span className="text-xs bg-black/30 px-2 py-0.5 rounded font-mono">
                {finding.cwe_id}
              </span>
            )}
          </div>
        </div>
      </div>

      {finding.remediation && (
        <div className="mt-3 pt-3 border-t border-white/10">
          <p className="text-xs font-semibold uppercase tracking-wide opacity-60 mb-1">Remediation</p>
          <p className="text-sm opacity-85">{finding.remediation}</p>
        </div>
      )}
    </div>
  )
}
