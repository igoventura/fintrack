import { Navigate, Route, Routes } from 'react-router-dom'

import { LoginPage } from '@/features/auth/LoginPage'
import { RequireAuth } from '@/features/auth/RequireAuth'
import { HomePage } from '@/features/home/HomePage'
import { supabaseConfigError } from '@/lib/supabase'

export default function App() {
  if (supabaseConfigError) {
    return (
      <div className="flex min-h-svh items-center justify-center bg-background p-6 text-foreground">
        <p className="max-w-md text-center text-sm text-destructive">{supabaseConfigError}</p>
      </div>
    )
  }

  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/"
        element={
          <RequireAuth>
            <HomePage />
          </RequireAuth>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
