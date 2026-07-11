export function formatCents(cents: number): string {
  return (cents / 100).toLocaleString('en-US', { style: 'currency', currency: 'USD' })
}

export function dollarsToCents(dollars: string): number {
  const parsed = Number.parseFloat(dollars)
  if (Number.isNaN(parsed)) return 0
  return Math.round(parsed * 100)
}
