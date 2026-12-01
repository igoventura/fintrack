import { Navigate, Route, Routes } from 'react-router-dom'

import { AppLayout } from '@/app/AppLayout'
import { AccountDetailPage } from '@/features/accounts/AccountDetailPage'
import { AccountFormPage } from '@/features/accounts/AccountFormPage'
import { AccountsPage } from '@/features/accounts/AccountsPage'
import { LoginPage } from '@/features/auth/LoginPage'
import { RequireAuth } from '@/features/auth/RequireAuth'
import { ConnectPage } from '@/features/connect/ConnectPage'
import { HomePage } from '@/features/home/HomePage'
import { HouseholdsPage } from '@/features/households/HouseholdsPage'
import { SpaceProvider } from '@/features/households/SpaceProvider'
import { InvestmentsPage } from '@/features/investments/InvestmentsPage'
import { ReconcilePage } from '@/features/reconcile/ReconcilePage'
import { CategoriesPage } from '@/features/transactions/CategoriesPage'
import { TransactionFormPage } from '@/features/transactions/TransactionFormPage'
import { TransactionsPage } from '@/features/transactions/TransactionsPage'
import { TransferFormPage } from '@/features/transactions/TransferFormPage'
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
        element={
          <RequireAuth>
            <SpaceProvider>
              <AppLayout />
            </SpaceProvider>
          </RequireAuth>
        }
      >
        <Route path="/" element={<HomePage />} />
        <Route path="/accounts" element={<AccountsPage />} />
        <Route path="/accounts/new" element={<AccountFormPage />} />
        <Route path="/accounts/:id" element={<AccountDetailPage />} />
        <Route path="/accounts/:id/edit" element={<AccountFormPage />} />
        <Route path="/transactions" element={<TransactionsPage />} />
        <Route path="/transactions/new" element={<TransactionFormPage />} />
        <Route path="/transactions/:id/edit" element={<TransactionFormPage />} />
        <Route path="/transfers/new" element={<TransferFormPage />} />
        <Route path="/categories" element={<CategoriesPage />} />
        <Route path="/households" element={<HouseholdsPage />} />
        <Route path="/investments" element={<InvestmentsPage />} />
        <Route path="/connect" element={<ConnectPage />} />
        <Route path="/reconcile" element={<ReconcilePage />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
