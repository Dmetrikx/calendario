import { Routes, Route } from 'react-router-dom'
import AppShell from '@/components/layout/AppShell'
import ItemsPage from '@/pages/ItemsPage'

export default function App() {
  return (
    <AppShell>
      <Routes>
        <Route path="/" element={<ItemsPage />} />
      </Routes>
    </AppShell>
  )
}
