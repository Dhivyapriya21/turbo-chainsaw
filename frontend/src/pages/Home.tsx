import { useEffect, useRef, useState } from 'react'
import { api } from '../api/client'
import CodeUpload from '../components/CodeUpload'
import ScanStatus from '../components/ScanStatus'
import ReportView from '../components/ReportView'
import type { Scan, Report, Finding } from '../api/client'

export default function Home() {
  const [activeScanId, setActiveScanId] = useState<number | null>(null)
  const [scan, setScan] = useState<Scan | null>(null)
  const [reportData, setReportData] = useState<{ report: Report; findings: Finding[] } | null>(null)
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null)

  const startPolling = (id: number) => {
    setActiveScanId(id)
    setReportData(null)
    pollRef.current = setInterval(async () => {
      try {
        const s = await api.getScan(id)
        setScan(s)
        if (s.status === 'done') {
          clearInterval(pollRef.current!)
          const r = await api.getReport(id)
          setReportData(r)
        } else if (s.status === 'failed') {
          clearInterval(pollRef.current!)
        }
      } catch {
        clearInterval(pollRef.current!)
      }
    }, 2000)
  }

  useEffect(() => () => { if (pollRef.current) clearInterval(pollRef.current) }, [])

  return (
    <div className="max-w-3xl mx-auto py-10 px-4">
      <CodeUpload onScanCreated={startPolling} />

      {scan && (
        <div className="mt-6 bg-gray-900 border border-gray-700 rounded-xl p-6">
          <div className="flex items-center justify-between mb-4">
            <h2 className="font-semibold text-white">Scan #{scan.id}</h2>
            <ScanStatus status={scan.status} />
          </div>

          {scan.status === 'running' && (
            <p className="text-gray-400 text-sm">
              Agent is analyzing your code... this may take 30–60 seconds.
            </p>
          )}

          {scan.status === 'failed' && (
            <p className="text-red-400 text-sm">Scan failed. Check that your ANTHROPIC_API_KEY is set correctly.</p>
          )}

          {reportData && (
            <ReportView report={reportData.report} findings={reportData.findings} />
          )}
        </div>
      )}
    </div>
  )
}
