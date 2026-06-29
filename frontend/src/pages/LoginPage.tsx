import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, setAuth } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { School } from '../types'
import { Icon } from '../components/Icon'
import './LoginPage.css'

export default function LoginPage() {
  const [mode, setMode] = useState<'pupil' | 'staff'>('pupil')
  const [schools, setSchools] = useState<School[]>([])
  const [schoolId, setSchoolId] = useState('')
  const [username, setUsername] = useState('')
  const [pin, setPin] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const { setUser } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    api.listSchools()
      .then(res => {
        const list = res.schools ?? []
        setSchools(list)
        if (list.length > 0) setSchoolId(list[0].id)
      })
      .catch(() => setError('Could not load schools'))
  }, [])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!schoolId) { setError('Please select your school'); return }
    setError('')
    setLoading(true)
    try {
      if (mode === 'pupil') {
        const res = await api.pupilLogin(schoolId, username, pin)
        setAuth(res.token, res.user)
        setUser(res.user)
      } else {
        const res = await api.staffLogin(schoolId, username, password)
        setAuth(res.token, res.user)
        localStorage.setItem('refresh_token', res.refresh_token)
        setUser(res.user)
      }
      navigate('/')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <div className="login-brand-panel">
        <div className="login-brand-inner">
          <div className="login-brand-logo">
            <Icon name="logo" size={36} />
          </div>
          <h1 className="login-brand-name">CreativeLabs</h1>
          <p className="login-brand-tagline">Where curiosity becomes mastery</p>

          <div className="login-illustration" aria-hidden="true">
            <svg viewBox="0 0 320 260" fill="none" xmlns="http://www.w3.org/2000/svg">
              {/* Stars */}
              <circle cx="30" cy="30" r="3" fill="#fcd34d" opacity="0.8"/>
              <circle cx="290" cy="50" r="4" fill="#fcd34d" opacity="0.6"/>
              <circle cx="60" cy="200" r="2.5" fill="white" opacity="0.5"/>
              <circle cx="270" cy="190" r="2" fill="#fcd34d" opacity="0.7"/>
              <circle cx="150" cy="20" r="2" fill="white" opacity="0.6"/>
              <circle cx="310" cy="130" r="3" fill="white" opacity="0.4"/>
              <circle cx="15" cy="140" r="2" fill="#fcd34d" opacity="0.5"/>

              {/* Pencil rocket */}
              <g transform="translate(120,40) rotate(25)">
                {/* Pencil body */}
                <rect x="0" y="0" width="24" height="80" rx="4" fill="white" opacity="0.95"/>
                <rect x="0" y="0" width="24" height="16" rx="4" fill="#fcd34d"/>
                {/* Pencil tip */}
                <path d="M0 80 L12 100 L24 80 Z" fill="white" opacity="0.9"/>
                <path d="M6 80 L12 95 L18 80 Z" fill="#f97316"/>
                {/* Pencil eraser line */}
                <rect x="0" y="60" width="24" height="4" fill="rgba(0,0,0,0.1)"/>
                {/* Flame / boost */}
                <ellipse cx="12" cy="108" rx="6" ry="10" fill="#f97316" opacity="0.8"/>
                <ellipse cx="12" cy="114" rx="3.5" ry="7" fill="#fcd34d" opacity="0.9"/>
              </g>

              {/* Orbiting math symbols */}
              <text x="55" y="100" fontSize="22" fill="white" opacity="0.7" fontWeight="bold">+</text>
              <text x="245" y="120" fontSize="18" fill="#fcd34d" opacity="0.8" fontWeight="bold">×</text>
              <text x="35" y="170" fontSize="16" fill="white" opacity="0.6" fontWeight="bold">÷</text>
              <text x="265" y="85" fontSize="20" fill="white" opacity="0.65" fontWeight="bold">%</text>

              {/* Stars sparkles */}
              <g opacity="0.7">
                <path d="M220 40 L221.5 44 L226 44 L222.5 46.5 L224 51 L220 48 L216 51 L217.5 46.5 L214 44 L218.5 44 Z" fill="#fcd34d"/>
              </g>
              <g opacity="0.5">
                <path d="M85 225 L86 228 L89 228 L86.8 230 L87.8 233 L85 231 L82.2 233 L83.2 230 L81 228 L84 228 Z" fill="white"/>
              </g>

              {/* Orbit trail */}
              <ellipse cx="160" cy="130" rx="90" ry="55" stroke="white" strokeWidth="1.5" fill="none" strokeDasharray="6 4" opacity="0.3" transform="rotate(-15,160,130)"/>
            </svg>
          </div>

          <ul className="login-features" aria-hidden="true">
            <li><Icon name="sparkles" size={16} /> Adaptive maths practice</li>
            <li><Icon name="target" size={16} /> Tracks your progress</li>
            <li><Icon name="award" size={16} /> Earn star badges</li>
          </ul>
        </div>
      </div>

      <div className="login-form-panel">
        <div className="login-card card">
          <div className="login-card-header">
            <h2>Welcome back</h2>
            <p>Sign in to continue your learning journey</p>
          </div>

          <div className="login-tabs" role="tablist">
            <button
              role="tab"
              aria-selected={mode === 'pupil'}
              className={`login-tab ${mode === 'pupil' ? 'active' : ''}`}
              onClick={() => setMode('pupil')}
              type="button"
            >
              <Icon name="user" size={16} />
              Pupil
            </button>
            <button
              role="tab"
              aria-selected={mode === 'staff'}
              className={`login-tab ${mode === 'staff' ? 'active' : ''}`}
              onClick={() => setMode('staff')}
              type="button"
            >
              <Icon name="users" size={16} />
              Staff
            </button>
          </div>

          <form onSubmit={handleSubmit} className="login-form">
            <div className="form-group">
              <label htmlFor="school">
                <Icon name="building" size={14} />
                School
              </label>
              <select
                id="school"
                className="input-field"
                value={schoolId}
                onChange={e => setSchoolId(e.target.value)}
                required
              >
                {schools.length === 0 ? (
                  <option value="">Loading schools...</option>
                ) : (
                  schools.map(s => (
                    <option key={s.id} value={s.id}>{s.name}</option>
                  ))
                )}
              </select>
            </div>

            <div className="form-group">
              <label htmlFor="username">
                <Icon name="user" size={14} />
                Username
              </label>
              <input
                id="username"
                className="input-field"
                value={username}
                onChange={e => setUsername(e.target.value)}
                autoComplete="username"
                placeholder={mode === 'pupil' ? 'e.g. james.smith' : 'Staff username'}
                required
              />
            </div>

            {mode === 'pupil' ? (
              <div className="form-group">
                <label htmlFor="pin">
                  <Icon name="zap" size={14} />
                  6-digit PIN
                </label>
                <input
                  id="pin"
                  className="input-field"
                  type="password"
                  inputMode="numeric"
                  pattern="[0-9]{6}"
                  maxLength={6}
                  value={pin}
                  onChange={e => setPin(e.target.value.replace(/\D/g, '').slice(0, 6))}
                  autoComplete="current-password"
                  placeholder="••••••"
                  required
                />
              </div>
            ) : (
              <div className="form-group">
                <label htmlFor="password">
                  <Icon name="zap" size={14} />
                  Password
                </label>
                <input
                  id="password"
                  className="input-field"
                  type="password"
                  value={password}
                  onChange={e => setPassword(e.target.value)}
                  autoComplete="current-password"
                  placeholder="Your password"
                  required
                />
              </div>
            )}

            {error && (
              <div className="login-error" role="alert">
                <Icon name="alert-triangle" size={16} />
                {error}
              </div>
            )}

            <button
              type="submit"
              className="btn-primary login-submit"
              disabled={loading || schools.length === 0}
            >
              {loading ? (
                <span className="btn-spinner" />
              ) : (
                <Icon name="arrow-right" size={18} />
              )}
              {loading ? 'Signing in…' : 'Sign In'}
            </button>
          </form>
        </div>

        <p className="login-footer">CreativeLabs · UK Primary Mathematics</p>
      </div>
    </div>
  )
}
