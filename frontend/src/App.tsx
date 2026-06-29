import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './context/AuthContext'
import LoginPage from './pages/LoginPage'
import PupilHome from './pages/PupilHome'
import PracticeSession from './pages/PracticeSession'
import ProgressPage from './pages/ProgressPage'
import TeacherDashboard from './pages/TeacherDashboard'
import AdminDashboard from './pages/AdminDashboard'
import PupilDetailPage from './pages/PupilDetailPage'
import SENCOPage from './pages/SENCOPage'
import InterventionsPage from './pages/InterventionsPage'
import MarkingPage from './pages/MarkingPage'

function ProtectedRoute({ children, roles }: { children: React.ReactNode; roles?: string[] }) {
  const { user, loading } = useAuth()
  if (loading) return <div className="loading-screen">Loading CreativeLabs…</div>
  if (!user) return <Navigate to="/login" replace />
  if (roles && !roles.includes(user.role)) return <Navigate to="/" replace />
  return <>{children}</>
}

function HomePage() {
  const { user, loading } = useAuth()
  if (loading) return <div className="loading-screen">Loading CreativeLabs…</div>
  if (!user) return <Navigate to="/login" replace />

  switch (user.role) {
    case 'pupil':
      return <PupilHome />
    case 'it_admin':
      return <AdminDashboard />
    case 'teacher':
    case 'senco':
    case 'headteacher':
      return <TeacherDashboard />
    default:
      return <div className="loading-screen">Unknown role — please sign in again</div>
  }
}

export default function App() {
  const { user } = useAuth()

  return (
    <Routes>
      <Route path="/login" element={user ? <Navigate to="/" replace /> : <LoginPage />} />
      <Route path="/" element={
        <ProtectedRoute>
          <HomePage />
        </ProtectedRoute>
      } />
      <Route path="/practice" element={
        <ProtectedRoute roles={['pupil']}>
          <PracticeSession />
        </ProtectedRoute>
      } />
      <Route path="/progress" element={
        <ProtectedRoute roles={['pupil']}>
          <ProgressPage />
        </ProtectedRoute>
      } />
      <Route path="/admin" element={
        <ProtectedRoute roles={['it_admin', 'headteacher']}>
          <AdminDashboard />
        </ProtectedRoute>
      } />
      <Route path="/teacher/pupil/:id" element={
        <ProtectedRoute roles={['teacher', 'senco', 'headteacher']}>
          <PupilDetailPage />
        </ProtectedRoute>
      } />
      <Route path="/staff/senco" element={
        <ProtectedRoute roles={['teacher', 'senco', 'headteacher']}>
          <SENCOPage />
        </ProtectedRoute>
      } />
      <Route path="/staff/interventions" element={
        <ProtectedRoute roles={['teacher', 'senco', 'headteacher']}>
          <InterventionsPage />
        </ProtectedRoute>
      } />
      <Route path="/staff/marking" element={
        <ProtectedRoute roles={['teacher', 'senco', 'headteacher']}>
          <MarkingPage />
        </ProtectedRoute>
      } />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
