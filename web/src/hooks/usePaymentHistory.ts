import { useState, useEffect, useCallback } from 'react'
import { paymentsApi } from '@/api/payments'
import type { PaymentLog } from '@/types/payment'

export function usePaymentHistory(paymentId: string, periods = 12) {
  const [logs, setLogs] = useState<PaymentLog[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await paymentsApi.history(paymentId, periods)
      setLogs(data ?? [])
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setLoading(false)
    }
  }, [paymentId, periods])

  useEffect(() => { load() }, [load])

  return { logs, loading, error, reload: load }
}
