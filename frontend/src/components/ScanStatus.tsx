import type { Scan } from '../api/client'

const statusStyles: Record<string, string> = {
  pending: 'bg-gray-700 text-gray-300',
  running: 'bg-blue-700 text-blue-100 animate-pulse',
  done:    'bg-green-700 text-green-100',
  failed:  'bg-red-700 text-red-100',
}

export default function ScanStatus({ status }: { status: Scan['status'] }) {
  return (
    <span className={`text-xs font-semibold px-2 py-1 rounded uppercase tracking-wide ${statusStyles[status]}`}>
      {status === 'running' ? '⟳ Scanning...' : status}
    </span>
  )
}
