import './App.css'
import { useEffect, useState } from 'react'
import { listRestaurants } from './api'
import type { Restaurant } from './types'

function App() {
  const [restaurants, setRestaurants] = useState<Restaurant[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    listRestaurants()
      .then((data) => {
        setRestaurants(data)
        setError(null)
      })
      .catch((err: unknown) => {
        setError(err instanceof Error ? err.message : 'Something went wrong')
      })
      .finally(() => setLoading(false))
  }, [])

  return (
    <main className="app">
      <h1>DateNight</h1>

      {loading && <p>Loading restaurants…</p>}

      {!loading && error && <p className="error">{error}</p>}

      {!loading && !error && restaurants.length === 0 && (
        <p>No restaurants yet.</p>
      )}

      {!loading && !error && restaurants.length > 0 && (
        <ul className="restaurant-list">
          {restaurants.map((r) => (
            <li className="restaurant-card" key={r.id}>
              <h2>{r.name}</h2>
              <p>
                {r.neighborhood} · {r.cuisine}
              </p>
              {r.notes && <p className="notes">{r.notes}</p>}
            </li>
          ))}
        </ul>
      )}
    </main>
  )
}

export default App