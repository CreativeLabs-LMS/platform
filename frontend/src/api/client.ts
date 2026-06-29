const API_BASE = '/api/v1'

function getToken(): string | null {
  return localStorage.getItem('token')
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  }
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText })) as { error?: string; code?: string }
    const msg = err.error || 'Request failed'
    throw new Error(err.code ? `${msg} [${err.code}]` : msg)
  }
  if (res.status === 204) return undefined as T
  return res.json()
}

export const api = {
  pupilLogin: (schoolId: string, username: string, pin: string) =>
    request<{ token: string; user: import('../types').User }>('/auth/pupil-login', {
      method: 'POST',
      body: JSON.stringify({ school_id: schoolId, username, pin }),
    }),

  staffLogin: (schoolId: string, username: string, password: string) =>
    request<{ token: string; refresh_token: string; user: import('../types').User }>('/auth/staff-login', {
      method: 'POST',
      body: JSON.stringify({ school_id: schoolId, username, password }),
    }),

  listSchools: () => request<{ schools: import('../types').School[] }>('/schools'),

  me: () => request<import('../types').User>('/auth/me'),

  getQueue: (opts?: { strand?: string; sub_skill_key?: string; refresh?: boolean; mode?: string }) => {
    const params = new URLSearchParams()
    if (opts?.strand) params.set('strand', opts.strand)
    if (opts?.sub_skill_key) params.set('sub_skill_key', opts.sub_skill_key)
    if (opts?.refresh) params.set('refresh', 'true')
    if (opts?.mode) params.set('mode', opts.mode)
    const qs = params.toString()
    return request<import('../types').SessionQueue>(`/session/queue${qs ? `?${qs}` : ''}`)
  },

  getModules: (yearGroup?: number, strand?: string) => {
    const params = new URLSearchParams()
    if (yearGroup) params.set('year_group', String(yearGroup))
    if (strand) params.set('strand', strand)
    const qs = params.toString()
    return request<{ modules: import('../types').CurriculumModule[] }>(`/curriculum/modules${qs ? `?${qs}` : ''}`)
  },

  getQuestion: (id: string) => request<import('../types').Question>(`/curriculum/questions/${id}`),

  submitAnswer: (payload: {
    session_id: string
    question_id: string
    pupil_answer: Record<string, unknown>
    response_time_ms: number
    hints_used: number
  }) => request<import('../types').AnswerResult>('/session/answer', {
    method: 'POST',
    body: JSON.stringify(payload),
  }),

  getSkills: () => request<{ skills: import('../types').SkillRating[] }>('/progress/skills'),

  getBadges: () => request<{ badges: { sub_skill_key: string; title: string; earned_at: string }[] }>('/progress/badges'),

  getClassOverview: (className?: string) =>
    request<{ class_name: string; overview: import('../types').ClassOverviewRow[] }>(
      `/teacher/class${className ? `?class_name=${encodeURIComponent(className)}` : ''}`
    ),

  getAlerts: () => request<{ alerts: import('../types').TeacherAlert[] }>('/teacher/alerts'),

  getPupil: (id: string) => request<{ pupil: import('../types').User; skills: import('../types').SkillRating[] }>(`/teacher/pupil/${id}`),

  getSessionHistory: () => request<{ sessions: { id: string; started_at: string; questions_total: number; questions_correct: number }[] }>('/session/history'),

  completeMTC: (payload: {
    session_id: string
    year_group: number
    questions_total: number
    questions_correct: number
    results: { factor_a: number; factor_b: number; is_correct: boolean; response_time_ms?: number }[]
  }) => request<{ assessment_id: string; analysis: import('../types').MTCAssessment }>('/session/mtc/complete', {
    method: 'POST',
    body: JSON.stringify(payload),
  }),

  getMTCProgress: () => request<{
    latest: { id: string; completed_at: string; questions_total: number; questions_correct: number } | null
    latest_results: { factor_a: number; factor_b: number; is_correct: boolean }[]
    analysis: import('../types').MTCAssessment | null
  }>('/progress/mtc'),

  getPupilMTC: (id: string) => request<{
    sessions: { id: string; completed_at: string; questions_total: number; questions_correct: number }[]
    latest_results: { factor_a: number; factor_b: number; is_correct: boolean }[]
    analysis: import('../types').MTCAssessment
  }>(`/teacher/pupil/${id}/mtc`),

  listClassrooms: () =>
    request<{ classrooms: import('../types').Classroom[] }>('/admin/classrooms'),

  createClassroom: (payload: { name: string; year_group?: number; teacher_id?: string }) =>
    request<{ id: string; name: string }>('/admin/classrooms', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  updateClassroom: (id: string, payload: { name?: string; year_group?: number; teacher_id?: string }) =>
    request<{ status: string }>(`/admin/classrooms/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  deleteClassroom: (id: string) =>
    request<void>(`/admin/classrooms/${id}`, { method: 'DELETE' }),

  listAdminUsers: (role?: 'pupil' | 'teacher' | 'staff') => {
    const qs = role ? `?role=${role}` : ''
    return request<{ users: import('../types').AdminUser[] }>(`/admin/users${qs}`)
  },

  createUser: (payload: {
    username: string
    display_name: string
    role: string
    year_group?: number
    class_name?: string
    pin?: string
    password?: string
  }) =>
    request<{ id: string }>('/admin/users', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  updateUser: (id: string, payload: {
    display_name?: string
    year_group?: number
    class_name?: string
    pin?: string
    password?: string
  }) =>
    request<{ status: string }>(`/admin/users/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  deleteUser: (id: string) =>
    request<void>(`/admin/users/${id}`, { method: 'DELETE' }),

  listAssessments: () =>
    request<{ assessments: { id: string; title: string; type: string; year_group: number; question_count: number; time_limit_minutes?: number }[] }>('/assessments'),

  startAssessment: (id: string) =>
    request<{ session_id: string; title: string; question_count: number }>(`/assessments/${id}/start`, { method: 'POST' }),

  getSchoolOverview: () =>
    request<{ overview: import('../types').ClassOverviewRow[] }>('/teacher/school'),

  updateSendFlags: (pupilId: string, flags: Record<string, boolean>) =>
    request<{ status: string }>(`/senco/pupil/${pupilId}/send-flags`, {
      method: 'PATCH',
      body: JSON.stringify(flags),
    }),

  assignTopic: (payload: { pupil_id: string; sub_skill_key?: string; assessment_id?: string }) =>
    request<{ status: string }>('/teacher/assign', { method: 'POST', body: JSON.stringify(payload) }),

  listClassPupils: (className?: string) => {
    const qs = className ? `?class_name=${encodeURIComponent(className)}` : ''
    return request<{ pupils: { id: string; username: string; display_name: string; year_group?: number; class_name?: string; send_flags?: Record<string, boolean> }[] }>(`/teacher/pupils${qs}`)
  },

  listInterventionGroups: () =>
    request<{ groups: { id: string; name: string; target_year_group?: number; sub_skill_keys: string[]; member_count: number }[] }>('/teacher/intervention-groups'),

  createInterventionGroup: (payload: { name: string; target_year_group?: number; sub_skill_keys?: string[]; pupil_ids?: string[] }) =>
    request<{ id: string }>('/teacher/intervention-groups', { method: 'POST', body: JSON.stringify(payload) }),

  listPendingMarkings: () =>
    request<{ markings: { id: string; pupil_id: string; pupil_name: string; question_id: string; prompt: string; pupil_answer: Record<string, unknown>; answered_at: string; partial_credit: number }[] }>('/teacher/markings/pending'),

  submitMarking: (id: string, payload: { correct: boolean; feedback?: string }) =>
    request<{ status: string }>(`/teacher/markings/${id}`, { method: 'POST', body: JSON.stringify(payload) }),

  bulkImportCSV: async (form: FormData) => {
    const token = getToken()
    const res = await fetch(`${API_BASE}/admin/users/bulk-csv`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText })) as { error?: string; code?: string }
    const msg = err.error || 'Import failed'
    throw new Error(err.code ? `${msg} [${err.code}]` : msg)
  }
    return res.json() as Promise<{ imported: number }>
  },
}

export function setAuth(token: string, user: import('../types').User) {
  localStorage.setItem('token', token)
  localStorage.setItem('user', JSON.stringify(user))
}

export function clearAuth() {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  localStorage.removeItem('refresh_token')
}

export function getStoredUser(): import('../types').User | null {
  const raw = localStorage.getItem('user')
  return raw ? JSON.parse(raw) : null
}
