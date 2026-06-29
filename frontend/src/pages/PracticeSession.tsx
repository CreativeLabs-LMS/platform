import { useState, useEffect, useRef, useCallback } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { speakText } from '../context/SendContext'
import { api } from '../api/client'
import { cacheQuestions, isOnline, queueOfflineAnswer, syncOfflineAnswers } from '../lib/offline'
import { Question, AnswerResult, QueueItem } from '../types'
import { getModuleComponent } from '../modules/registry'
import { MTCHeatMap, MTCResult } from '../components/MTCHeatMap'
import { MTCAssessmentPanel } from '../components/MTCAssessmentPanel'
import { MTCAssessment } from '../types'
import { normalizeMTCAssessment } from '../lib/mtc'
import { Icon } from '../components/Icon'
import './PracticeSession.css'

export default function PracticeSession() {
  const { user } = useAuth()
  const [sessionId, setSessionId] = useState('')
  const [queue, setQueue] = useState<string[]>([])
  const [continuous, setContinuous] = useState(false)
  const [currentIndex, setCurrentIndex] = useState(0)
  const [question, setQuestion] = useState<Question | null>(null)
  const [feedback, setFeedback] = useState<AnswerResult | null>(null)
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [completed, setCompleted] = useState(false)
  const [correctCount, setCorrectCount] = useState(0)
  const [mtcLabel, setMtcLabel] = useState('')
  const [mtcResults, setMtcResults] = useState<MTCResult[]>([])
  const [mtcAnalysis, setMtcAnalysis] = useState<MTCAssessment | null>(null)
  const [mtcSaving, setMtcSaving] = useState(false)
  const mtcSavedRef = useRef(false)
  const startTime = useRef(Date.now())
  const autoAdvanceTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const strand = searchParams.get('strand') ?? undefined
  const subSkillKey = searchParams.get('sub_skill_key') ?? undefined
  const isMTC = searchParams.get('mode') === 'mtc'
  const topicLabel = isMTC ? mtcLabel || 'MTC' : strand ? strand.replace(/_/g, ' ') : undefined

  useEffect(() => {
    api.getQueue({
      strand,
      sub_skill_key: subSkillKey,
      mode: isMTC ? 'mtc' : undefined,
      refresh: !!(strand || subSkillKey || isMTC),
    }).then(q => {
      setSessionId(q.session_id)
      if (q.label) setMtcLabel(q.label)
      setContinuous(!!q.continuous && !isMTC)
      const ids = q.items?.map((i: QueueItem) => i.question_id) ?? []
      setQueue(ids)
      if (ids.length > 0) loadQuestion(ids[0])
      else setLoading(false)
    }).catch(() => setLoading(false))

    syncOfflineAnswers(p => api.submitAnswer(p as Parameters<typeof api.submitAnswer>[0])).catch(() => {})
  }, [strand, subSkillKey, isMTC])

  useEffect(() => {
    if (!completed || !isMTC || mtcSavedRef.current || mtcResults.length === 0 || !sessionId) return
    mtcSavedRef.current = true
    setMtcSaving(true)
    const score = mtcResults.filter(r => r.correct).length
    api.completeMTC({
      session_id: sessionId,
      year_group: user?.year_group ?? 3,
      questions_total: mtcResults.length,
      questions_correct: score,
      results: mtcResults.map(r => ({
        factor_a: r.table,
        factor_b: r.multiplier,
        is_correct: r.correct,
        response_time_ms: r.response_time_ms,
      })),
    })
      .then(res => setMtcAnalysis(normalizeMTCAssessment(res.analysis)))
      .catch(() => {})
      .finally(() => setMtcSaving(false))
  }, [completed, isMTC, mtcResults, sessionId, user?.year_group])

  const loadQuestion = async (id: string) => {
    setLoading(true)
    setFeedback(null)
    startTime.current = Date.now()
    try {
      const q = await api.getQuestion(id)
      setQuestion(q)
      cacheQuestions([{ id: q.id, data: q }]).catch(() => {})
      const tts = !!(user?.send_flags as Record<string, boolean> | undefined)?.text_to_speech
      if (tts && q.question_data.prompt) speakText(q.question_data.prompt, true)
    } finally {
      setLoading(false)
    }
  }

  const advanceToNext = useCallback((nextId?: string) => {
    if (nextId) {
      setCurrentIndex(i => i + 1)
      loadQuestion(nextId)
    } else if (!continuous) {
      setCompleted(true)
    }
  }, [continuous])

  const finishPractice = () => {
    navigate('/')
  }

  const handleSubmit = useCallback(async (answer: Record<string, unknown>) => {
    if (!question || submitting) return
    setSubmitting(true)
    const responseTime = Date.now() - startTime.current
    const config = question.question_data.config as { table?: number; multiplier?: number }
    const payload = {
      session_id: sessionId,
      question_id: question.id,
      pupil_answer: answer,
      response_time_ms: responseTime,
      hints_used: 0,
    }

    if (isMTC) {
      const userAnswer = answer.answer as number
      const correctAnswer = (config.table ?? 0) * (config.multiplier ?? 0)
      const isCorrect = userAnswer === correctAnswer
      setMtcResults(prev => [...prev, {
        table: config.table ?? 0,
        multiplier: config.multiplier ?? 0,
        correct: isCorrect,
        response_time_ms: responseTime,
      }])
      if (isCorrect) setCorrectCount(c => c + 1)
    }

    if (!isOnline()) {
      await queueOfflineAnswer(payload)
      if (isMTC) {
        setSubmitting(false)
        return
      }
      setFeedback({
        is_correct: true,
        partial_credit: 1,
        ems_delta: 0,
        new_ems: 0,
        feedback: { message: 'Saved offline — will sync when connected.', type: 'success' },
      })
      setSubmitting(false)
      return
    }
    try {
      const result = await api.submitAnswer(payload)
      if (!isMTC) {
        setFeedback(result)
      }
      if (result.is_correct || result.partial_credit >= 0.5) {
        if (!isMTC) setCorrectCount(c => c + 1)
      }
      if (isMTC) {
        setSubmitting(false)
        setTimeout(() => advanceToNext(result.next_question_id), 400)
        return
      }
      if (continuous && result.next_question_id) {
        // Auto-advance after 3.5s but let the pupil click Next immediately
        autoAdvanceTimer.current = setTimeout(() => advanceToNext(result.next_question_id), 3500)
      } else if (!result.next_question_id) {
        setTimeout(() => setCompleted(true), 3000)
      }
    } catch {
      if (isMTC) {
        setSubmitting(false)
        advanceToNext(undefined)
        return
      }
      setFeedback({
        is_correct: false,
        partial_credit: 0,
        ems_delta: 0,
        new_ems: 0,
        feedback: { message: 'Something went wrong. Try again.', type: 'error' },
      })
    } finally {
      if (!isMTC) setSubmitting(false)
    }
  }, [question, sessionId, submitting, isMTC, continuous, advanceToNext])

  const handleNext = () => {
    if (!feedback?.next_question_id) return
    if (autoAdvanceTimer.current) {
      clearTimeout(autoAdvanceTimer.current)
      autoAdvanceTimer.current = null
    }
    advanceToNext(feedback.next_question_id)
  }

  if (completed) {
    if (isMTC) {
      const total = queue.length
      const score = mtcResults.filter(r => r.correct).length
      return (
        <div className="session-complete mtc-complete">
          <div className="celebration mtc-complete-card" aria-live="polite">
            <div className="celebration-icon"><Icon name="target" size={36} /></div>
            <h1>{mtcLabel || 'MTC Complete'}</h1>
            <p className="mtc-score">{score} / {total} correct</p>
            <p className="mtc-subtitle">
              {user?.year_group && user.year_group >= 4
                ? 'This matches the real Year 4 MTC — 25 questions, 6 seconds each.'
                : 'Keep practising — you are building up to the Year 4 tables check!'}
            </p>
            <MTCHeatMap results={mtcResults} yearGroup={user?.year_group ?? 3} />
            {mtcSaving && <p className="mtc-saving">Saving your results…</p>}
            {mtcAnalysis && <MTCAssessmentPanel analysis={mtcAnalysis} />}
            <div className="mtc-actions">
              <button className="btn-primary" onClick={() => navigate('/practice?mode=mtc')}>Try Again</button>
              <button className="btn-secondary" onClick={() => navigate('/')}>Back to Home</button>
            </div>
          </div>
        </div>
      )
    }
    return (
      <div className="session-complete">
        <div className="celebration" aria-live="polite">
          <div className="celebration-icon"><Icon name="trophy" size={36} /></div>
          <h1>Session Complete!</h1>
          <p>You got <strong>{correctCount}</strong> out of <strong>{currentIndex + 1}</strong> correct. Brilliant work!</p>
          <button className="btn-primary" onClick={() => navigate('/')}>Back to Home</button>
        </div>
      </div>
    )
  }

  const ModuleComponent = question ? getModuleComponent(question.question_data.ui_component) : null
  const progressLabel = continuous
    ? `Question ${currentIndex + 1}`
    : `Q${currentIndex + 1} of ${queue.length || 1}`

  return (
    <div className={`practice-session ${isMTC ? 'practice-mtc' : ''} ${continuous ? 'practice-continuous' : ''}`}>
      <div className="session-chrome">
        <Link to="/" className="btn-secondary home-btn">
          <Icon name="arrow-left" size={15} />
          Home
        </Link>
        <div className="session-progress">
          <div className="session-progress-top">
            <span>{progressLabel}</span>
            {topicLabel && <span className="topic-badge">{topicLabel}</span>}
            {isMTC && <span className="topic-badge mtc-timer-badge"><Icon name="clock" size={12} /> 6s</span>}
            {continuous && <span className="topic-badge continuous-badge">Keep going!</span>}
          </div>
          {!continuous && (
            <div className="progress-bar" role="progressbar" aria-valuenow={currentIndex + 1} aria-valuemax={queue.length || 1}>
              <div className="progress-fill" style={{ width: `${queue.length ? ((currentIndex + 1) / queue.length) * 100 : 0}%` }} />
            </div>
          )}
        </div>
        {continuous && (
          <button className="btn-secondary help-btn" onClick={finishPractice}>Finish</button>
        )}
      </div>

      {loading ? (
        <div className="module-loading">Loading question...</div>
      ) : question && ModuleComponent ? (
        <div className="module-container card">
          {!isMTC && <h2 className="question-prompt">{question.question_data.prompt}</h2>}
          {isMTC && <h2 className="question-prompt mtc-prompt">{question.question_data.prompt}</h2>}
          <ModuleComponent
            question={question}
            onSubmit={answer => handleSubmit(answer)}
            disabled={submitting || (!isMTC && !!feedback)}
          />
        </div>
      ) : (
        <div className="module-loading">Question type not found.</div>
      )}

      {!isMTC && feedback && (
        <div className={`feedback-panel card feedback-${feedback.feedback.type}`} role="status">
          <p className={`feedback-${feedback.feedback.type}`}>{feedback.feedback.message}</p>
          {feedback.next_question_id ? (
            <>
              <button className="btn-primary" onClick={handleNext}>Next Question →</button>
              {continuous && (
                <p className="continuous-next-hint">Auto-advancing in a moment…</p>
              )}
            </>
          ) : (
            <p>Finishing session...</p>
          )}
        </div>
      )}
    </div>
  )
}
