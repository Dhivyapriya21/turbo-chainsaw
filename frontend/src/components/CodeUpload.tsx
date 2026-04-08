import { useState } from 'react'
import { api } from '../api/client'

interface Props {
  onScanCreated: (scanId: number) => void
}

export default function CodeUpload({ onScanCreated }: Props) {
  const [mode, setMode] = useState<'code' | 'path'>('code')
  const [value, setValue] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!value.trim()) return
    setLoading(true)
    setError('')
    try {
      const scan = await api.createScan(value.trim())
      onScanCreated(scan.id)
      setValue('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to start scan')
    } finally {
      setLoading(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="bg-gray-900 border border-gray-700 rounded-xl p-6">
      <h2 className="text-lg font-semibold mb-4 text-white">New Security Scan</h2>

      {/* Mode toggle */}
      <div className="flex gap-2 mb-4">
        {(['code', 'path'] as const).map(m => (
          <button
            key={m}
            type="button"
            onClick={() => { setMode(m); setValue('') }}
            className={`px-4 py-1.5 rounded-full text-sm font-medium transition-colors ${
              mode === m ? 'bg-indigo-600 text-white' : 'bg-gray-800 text-gray-400 hover:bg-gray-700'
            }`}
          >
            {m === 'code' ? 'Paste Code' : 'File / Directory Path'}
          </button>
        ))}
      </div>

      {mode === 'code' ? (
        <textarea
          value={value}
          onChange={e => setValue(e.target.value)}
          placeholder="Paste your code here for security analysis..."
          rows={12}
          className="w-full bg-gray-800 border border-gray-600 rounded-lg p-3 text-sm font-mono text-gray-100 resize-none focus:outline-none focus:border-indigo-500"
        />
      ) : (
        <input
          value={value}
          onChange={e => setValue(e.target.value)}
          placeholder="e.g. C:\Projects\myapp  or  ./src/auth.js"
          className="w-full bg-gray-800 border border-gray-600 rounded-lg p-3 text-sm font-mono text-gray-100 focus:outline-none focus:border-indigo-500"
        />
      )}

      {error && <p className="text-red-400 text-sm mt-2">{error}</p>}

      <button
        type="submit"
        disabled={loading || !value.trim()}
        className="mt-4 w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 disabled:bg-gray-700 disabled:text-gray-500 text-white font-semibold rounded-lg transition-colors"
      >
        {loading ? 'Starting scan...' : 'Run Security Scan'}
      </button>
    </form>
  )
}
