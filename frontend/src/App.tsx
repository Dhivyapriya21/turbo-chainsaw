import { useState } from 'react'
import Home from './pages/Home'
import Reports from './pages/Reports'

type Tab = 'scan' | 'reports'

export default function App() {
  const [tab, setTab] = useState<Tab>('scan')

  return (
    <div className="min-h-screen bg-gray-950">
      {/* Header */}
      <header className="bg-gray-900 border-b border-gray-800 sticky top-0 z-10">
        <div className="max-w-4xl mx-auto px-4 h-14 flex items-center justify-between">
          <div className="flex items-center gap-2">
            <span className="text-indigo-400 text-xl font-bold">🛡 SecAud</span>
            <span className="text-gray-500 text-sm hidden sm:block">Security Audit Agent</span>
          </div>
          <nav className="flex gap-1">
            {(['scan', 'reports'] as Tab[]).map(t => (
              <button
                key={t}
                onClick={() => setTab(t)}
                className={`px-4 py-1.5 rounded-lg text-sm font-medium capitalize transition-colors ${
                  tab === t
                    ? 'bg-indigo-600 text-white'
                    : 'text-gray-400 hover:text-white hover:bg-gray-800'
                }`}
              >
                {t === 'scan' ? 'New Scan' : 'Reports'}
              </button>
            ))}
          </nav>
        </div>
      </header>

      {/* Page */}
      {tab === 'scan' ? <Home /> : <Reports />}
    </div>
  )
}
