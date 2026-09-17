import { useCallback, useEffect, useState } from 'react'
import { createRestaurant, deleteRestaurant, listRestaurants, updateRestaurant } from './api'
import RestaurantForm from './components/RestaurantForm'
import RestaurantList from './components/RestaurantList'
import type { Restaurant, RestaurantInput } from './types'
import './App.css'

type FormState = { mode: 'closed' } | { mode: 'new' } | { mode: 'edit'; restaurant: Restaurant }

function App() {
  const [restaurants, setRestaurants] = useState<Restaurant[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [form, setForm] = useState<FormState>({ mode: 'closed' })

  const refresh = useCallback(async () => {
    try {
      const data = await listRestaurants()
      setRestaurants(data)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    listRestaurants()
      .then((data) => {
        if (cancelled) return
        setRestaurants(data)
        setError(null)
      })
      .catch((err) => {
        if (cancelled) return
        setError(err instanceof Error ? err.message : 'Something went wrong')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  const handleSubmit = async (input: RestaurantInput) => {
    if (form.mode === 'edit') {
      await updateRestaurant(form.restaurant.id, input)
    } else {
      await createRestaurant(input)
    }
    setForm({ mode: 'closed' })
    await refresh()
  }

  const handleDelete = async (restaurant: Restaurant) => {
    if (!window.confirm(`Delete ${restaurant.name}?`)) {
      return
    }
    try {
      await deleteRestaurant(restaurant.id)
      await refresh()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    }
  }

  return (
    <main className="app">
      <div className="app-header">
        <h1>DateNight</h1>
        {form.mode === 'closed' && (
          <button type="button" onClick={() => setForm({ mode: 'new' })}>
            Add restaurant
          </button>
        )}
      </div>

      {form.mode !== 'closed' && (
        <RestaurantForm
          initial={form.mode === 'edit' ? form.restaurant : undefined}
          title={form.mode === 'edit' ? 'Edit restaurant' : 'Add restaurant'}
          submitLabel={form.mode === 'edit' ? 'Save changes' : 'Add restaurant'}
          onSubmit={handleSubmit}
          onCancel={() => setForm({ mode: 'closed' })}
        />
      )}

      {loading && <p>Loading restaurants…</p>}

      {!loading && error && <p className="error">{error}</p>}

      {!loading && !error && restaurants.length === 0 && <p>No restaurants yet.</p>}

      {!loading && !error && restaurants.length > 0 && (
        <RestaurantList
          restaurants={restaurants}
          onEdit={(r) => setForm({ mode: 'edit', restaurant: r })}
          onDelete={handleDelete}
        />
      )}
    </main>
  )
}

export default App