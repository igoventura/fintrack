// Supabase browser client. Auth lives in Supabase; the Go API only receives the
// access token as a Bearer header (see docs/assets/architecture.md → Auth flow).
import { createClient } from '@supabase/supabase-js'

const url = import.meta.env.VITE_SUPABASE_URL
const key = import.meta.env.VITE_SUPABASE_PUBLISHABLE_KEY

export const supabaseConfigError =
  !url || !key ? 'Set VITE_SUPABASE_URL and VITE_SUPABASE_PUBLISHABLE_KEY in .env' : null

export const supabase = createClient(url || 'http://127.0.0.1:54321', key || 'missing-key', {
  auth: {
    persistSession: true,
    autoRefreshToken: true,
    detectSessionInUrl: true,
  },
})
