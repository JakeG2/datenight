import { useState, type FormEvent } from 'react'
import type { RestaurantInput } from '../types'

interface RestaurantFormProps {
  initial?: RestaurantInput
  title: string
  submitLabel: string
  onSubmit: (input: RestaurantInput) => Promise<void>
  onCancel: () => void
}

export default function RestaurantForm({
  initial,
  title,
  submitLabel,
  onSubmit,
  onCancel,
}: RestaurantFormProps) {
  const [name, setName] = useState(initial?.name ?? '')
  const [neighborhood, setNeighborhood] = useState(initial?.neighborhood ?? '')
  const [cuisine, setCuisine] = useState(initial?.cuisine ?? '')
  const [notes, setNotes] = useState(initial?.notes ?? '')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await onSubmit({ name, neighborhood, cuisine, notes })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
      setBusy(false)
    }
  }

  return (
    <form className="restaurant-form" onSubmit={handleSubmit}>
      <h2>{title}</h2>

      {error && <p className="error">{error}</p>}

      <label className="form-field">
        Name *
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
          autoFocus
        />
      </label>

      <label className="form-field">
        Neighborhood
        <input value={neighborhood} onChange={(e) => setNeighborhood(e.target.value)} />
      </label>

      <label className="form-field">
        Cuisine
        <input value={cuisine} onChange={(e) => setCuisine(e.target.value)} />
      </label>

      <label className="form-field">
        Notes
        <textarea value={notes} onChange={(e) => setNotes(e.target.value)} rows={3} />
      </label>

      <div className="form-actions">
        <button type="submit" disabled={busy || name.trim() === ''}>
          {busy ? 'Saving…' : submitLabel}
        </button>
        <button type="button" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </form>
  )
}