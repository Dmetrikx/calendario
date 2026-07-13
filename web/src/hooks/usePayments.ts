import { useState, useEffect, useCallback } from 'react'
import { paymentsApi, type PaymentInput } from '@/api/payments'
import type { PaymentWithStatus } from '@/types/payment'

export function usePayments() {
  const [payments, setPayments] = useState<PaymentWithStatus[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await paymentsApi.list()
      setPayments(data ?? [])
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  const createPayment = useCallback(async (input: PaymentInput) => {
    await paymentsApi.create(input)
    await load()
  }, [load])

  const deletePayment = useCallback(async (id: string) => {
    await paymentsApi.delete(id)
    setPayments(prev => prev.filter(p => p.id !== id))
  }, [])

  const markPaid = useCallback(async (id: string, periodKey: string) => {
    await paymentsApi.markPaid(id, periodKey)
    await load()
  }, [load])

  const markAutopay = useCallback(async (id: string, periodKey: string) => {
    await paymentsApi.markAutopay(id, periodKey)
    await load()
  }, [load])

  const markUnpaid = useCallback(async (id: string, periodKey: string) => {
    await paymentsApi.markUnpaid(id, periodKey)
    await load()
  }, [load])

  return { payments, loading, error, reload: load, createPayment, deletePayment, markPaid, markAutopay, markUnpaid }
}
