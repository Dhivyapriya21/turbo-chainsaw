import { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { Scan, Report, Finding } from '../api/client'
import ScanStatus from '../components/ScanStatus'
import ReportView from '../components/ReportView'

export default function Reports() {
  const [scans, setScans] = useState<Scan[]>([])
  const [selected, setSelected] = useState<number | null>(null)
  const [reportData, setReportData] = useState<{ report: Report; findings: Finding[] } | null>(null)

  useEffect(() => {
    api.listScans().then(setScans).catch(console.error)
  }, [])

  const openReport = async (id: number) => {
    setSelected(id)
    setReportData(null)
    try {
      const r = await api.getReport(id)
      setReportData(r)
    } catch {
      setReportData(null)
    }
  }

  const deleteScan = async (id: number, e: React.MouseEvent) => {
    e.stopPropagation()
    await api.deleteScan(id)
    setScans(s => s.filter(sc => sc.id !== id))
    if (selected === id) { setSelected(null); setReportData(null) }
  }

  return (
    <div className="max-w-4xl mx-auto py-10 px-4 flex gap-6">
      {/* Sidebar */}
      <div className="w-64 shrink-0">
        <h2 className="font-semibold text-white mb-3">Past Scans</h2>
        {scans.length === 0 && <p className="text-gray-500 text-sm">No scans yet.</p>}
        <div className="space-y-2">
          {scans.map(scan => (
            <div
              key={scan.id}
              onClick={() => openReport(scan.id)}
              className={`cursor-pointer bg-gray-800 hover:bg-gray-700 rounded-lg p-3 border-2 transition-colors ${
                selected === scan.id ? 'border-indigo-500' : 'border-transparent'
              }`}
            >
              <div className="flex items-center justify-between mb-1">
                <span className="text-sm font-medium text-white">#{scan.id}</span>
                <ScanStatus status={scan.status} />
              </div>
              <p className="text-xs text-gray-400 truncate">{scan.target.slice(0, 40)}</p>
              <div className="flex items-center justify-between mt-2">
                <span className="text-xs text-gray-500">
                  {new Date(scan.created_at).toLocaleDateString()}
                </span>
                <button
                  onClick={e => deleteScan(scan.id, e)}
                  className="text-xs text-red-500 hover:text-red-400"
                >
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Report detail */}
      <div className="flex-1">
        {!selected && (
          <p className="text-gray-500 text-center mt-20">Select a scan to view its report.</p>
        )}
        {selected && !reportData && (
          <p className="text-gray-400 text-center mt-20">Loading report...</p>
        )}
        {reportData && (
          <ReportView report={reportData.report} findings={reportData.findings} />
        )}
      </div>
    </div>
  )
}
