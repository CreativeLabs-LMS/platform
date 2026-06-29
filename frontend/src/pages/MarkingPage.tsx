import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api/client'
import { Icon } from '../components/Icon'
import './StaffPages.css'

type Marking = {
  id: string
  pupil_id: string
  pupil_name: string
  prompt: string
  pupil_answer: Record<string, unknown>
  answered_at: string
}

export default function MarkingPage() {
  const [markings, setMarkings] = useState<Marking[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<string | null>(null)

  const load = () => {
    setLoading(true)
    api.listPendingMarkings()
      .then(res => setMarkings(res.markings))
      .catch(err => setError(err instanceof Error ? err.message : 'Failed to load'))
      .finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

  const mark = async (id: string, correct: boolean) => {
    setBusy(id)
    try {
      await api.submitMarking(id, { correct, feedback: correct ? 'Approved' : 'Needs more detail' })
      setMarkings(prev => prev.filter(m => m.id !== id))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Marking failed')
    } finally {
      setBusy(null)
    }
  }

  const answerText = (ans: Record<string, unknown>) => {
    if (typeof ans.explanation === 'string') return ans.explanation
    if (typeof ans.text === 'string') return ans.text
    return JSON.stringify(ans, null, 2)
  }

  return (
    <div className="staff-page page-shell">
      <Link to="/" className="back-link btn-secondary btn-sm">
        <Icon name="arrow-left" size={15} />
        Dashboard
      </Link>

      <header className="staff-header">
        <div>
          <div className="staff-title-row">
            <Icon name="pencil" size={22} />
            <h1>Manual Marking</h1>
          </div>
          <p className="staff-subtitle">Review “Explain the Mistake” pupil responses</p>
        </div>
        <button className="btn-secondary" onClick={load}>Refresh</button>
      </header>

      {error && <div className="staff-error" role="alert">{error}</div>}

      {loading ? (
        <div className="staff-loading">Loading queue…</div>
      ) : markings.length === 0 ? (
        <p className="empty-state card" style={{ padding: 24 }}>No responses waiting for review — great work!</p>
      ) : (
        <ul className="marking-list">
          {markings.map(m => (
            <li key={m.id} className="card marking-card">
              <div className="marking-header">
                <Link to={`/teacher/pupil/${m.pupil_id}`} className="marking-pupil">{m.pupil_name}</Link>
                <time className="marking-time">{new Date(m.answered_at).toLocaleString()}</time>
              </div>
              <p className="marking-prompt"><strong>Question:</strong> {m.prompt}</p>
              <blockquote className="marking-answer">{answerText(m.pupil_answer)}</blockquote>
              <div className="marking-actions">
                <button
                  className="btn-primary"
                  disabled={busy === m.id}
                  onClick={() => mark(m.id, true)}
                >
                  Accept
                </button>
                <button
                  className="btn-secondary"
                  disabled={busy === m.id}
                  onClick={() => mark(m.id, false)}
                >
                  Reject
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
