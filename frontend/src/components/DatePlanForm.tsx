import { useState, type FormEvent } from 'react'
import type { DatePlanInput, Restaurant } from '../types'

interface DatePlanFormProps {
  restaurants: Restaurant[]
  onSubmit: (input: DatePlanInput) => Promise<void>
  onCancel: () => void
}

export default function DatePlanForm({ restaurants, onSubmit, onCancel }: DatePlanFormProps) {
  const [title, setTitle] = useState('')
  const [notes, setNotes] = useState('')
  const [restaurantIds, setRestaurantIds] = useState<number[]>([])
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const toggle = (id: number) => {
    setRestaurantIds((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]))
  }

  const orderLabel = restaurantIds
    .map((id) => restaurants.find((r) => r.id === id)?.name)
    .filter(Boolean)
    .join(' → ')

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await onSubmit({ title, notes, restaurant_ids: restaurantIds })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
      setBusy(false)
    }
  }

  return (
    <form className="form-card" onSubmit={handleSubmit}>
      <h2>New date plan</h2>

      {error && <p className="error">{error}</p>}

      <label className="form-field">
        Title *
        <input value={title} onChange={(e) => setTitle(e.target.value)} required autoFocus />
      </label>

      <label className="form-field">
        Notes
        <textarea value={notes} onChange={(e) => setNotes(e.target.value)} rows={2} />
      </label>

      <fieldset className="form-field">
        <legend>Stops, in the order you pick them</legend>
        {restaurants.length === 0 && <p>No restaurants yet.</p>}
        {restaurants.map((r) => (
          <label className="checkbox-row" key={r.id}>
            <input
              type="checkbox"
              checked={restaurantIds.includes(r.id)}
              onChange={() => toggle(r.id)}
            />
            {r.name}
          </label>
        ))}
        {orderLabel && <p className="notes">Order: {orderLabel}</p>}
      </fieldset>

      <div className="form-actions">
        <button type="submit" disabled={busy || title.trim() === ''}>
          {busy ? 'Saving…' : 'Create plan'}
        </button>
        <button type="button" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </form>
  )
}