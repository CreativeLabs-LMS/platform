export interface School {
  id: string
  name: string
  slug: string
  local_authority?: string
}

export interface User {
  id: string
  school_id: string
  role: 'pupil' | 'teacher' | 'senco' | 'headteacher' | 'it_admin'
  username: string
  year_group?: number
  class_name?: string
  display_name: string
  send_flags?: Record<string, unknown>
}

export interface CurriculumModule {
  id: string
  strand: string
  sub_skill_key: string
  year_group: number
  title: string
  nc_objective?: string
  cpa_stage?: string
}

export interface Question {
  id: string
  module_id: string
  difficulty_rating: number
  question_data: QuestionData
  scaffolding_hints?: string[] | null
  sub_skill_key?: string
}

export interface QuestionData {
  ui_component: string
  prompt: string
  config: Record<string, unknown>
}

export interface QueueItem {
  question_id: string
  position: number
}

export interface SessionQueue {
  session_id: string
  items: QueueItem[]
  total: number
  continuous?: boolean
  mode?: string
  time_limit_seconds?: number
  label?: string
}

export interface AnswerResult {
  is_correct: boolean
  partial_credit: number
  ems_delta: number
  new_ems: number
  feedback: { message: string; type: string }
  next_question_id?: string
  scaffolding?: string
}

export interface SkillRating {
  sub_skill_key: string
  ems: number
  title?: string
  mastery_level: string
  total_attempts: number
  correct_streak: number
}

export interface ClassOverviewRow {
  sub_skill_key: string
  sub_skill_title: string
  school_avg_ems?: number
  class_avg_ems: number
  struggling_count: number
  mastered_count: number
}

export interface TeacherAlert {
  id: string
  pupil_id: string
  pupil_name: string
  sub_skill_key: string
  message: string
  created_at: string
}

export interface Classroom {
  id: string
  name: string
  year_group?: number
  teacher_id?: string
  teacher_name?: string
  pupil_count: number
}

export interface AdminUser {
  id: string
  username: string
  display_name: string
  role: User['role']
  year_group?: number
  class_name?: string
  created_at: string
}

export interface MTCAssessment {
  summary: string
  overall_accuracy: number
  weak_facts: { factor_a: number; factor_b: number; attempts: number; correct: number; accuracy: number }[]
  strong_facts: { factor_a: number; factor_b: number; accuracy: number }[]
  patterns: { type: string; description: string; severity: string }[]
  practice_plan: { factor_a: number; factor_b: number; label: string; reason: string }[]
  recommendations: string[]
}

export interface QuestionProps {
  question: Question
  onSubmit: (answer: Record<string, unknown>, hintsUsed: number) => void
  disabled?: boolean
  sendFlags?: Record<string, unknown>
}
