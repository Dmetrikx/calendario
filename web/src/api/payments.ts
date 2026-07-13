import { api } from './client'
import type { Payment, PaymentWithStatus, PaymentLog, Frequency, AmountType } from '@/types/payment'

export interface PaymentInput {
  name: string
  amount_cents: number
  amount_type: AmountType
  category: string
  frequency: Frequency
  anchor_date: string
  notes: string
  active?: boolean
}

export const paymentsApi = {
  list: () => api.get<PaymentWithStatus[]>('/payments'),

  get: (id: string) => api.get<Payment>(`/payments/${id}`),

  create: (input: PaymentInput) => api.post<Payment>('/payments', input),

  update: (id: string, input: PaymentInput) => api.put<Payment>(`/payments/${id}`, input),

  delete: (id: string) => api.delete(`/payments/${id}`),

  markPaid: (id: string, periodKey: string, amountPaidCents?: number) =>
    api.post<PaymentLog>(
      `/payments/${id}/logs/${periodKey}/paid`,
      amountPaidCents != null ? { amount_paid_cents: amountPaidCents } : undefined,
    ),

  markAutopay: (id: string, periodKey: string, amountPaidCents?: number) =>
    api.post<PaymentLog>(
      `/payments/${id}/logs/${periodKey}/autopay`,
      amountPaidCents != null ? { amount_paid_cents: amountPaidCents } : undefined,
    ),

  markUnpaid: (id: string, periodKey: string) =>
    api.post<PaymentLog>(`/payments/${id}/logs/${periodKey}/unpaid`),

  history: (id: string, periods = 12) =>
    api.get<PaymentLog[]>(`/payments/${id}/logs?periods=${periods}`),
}
