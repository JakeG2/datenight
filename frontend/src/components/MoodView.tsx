import { useState } from 'react'
import type { FormEvent } from 'react'
import { searchRestaurants } from '../api'
import type { Restaurant } from '../types'

export default function MoodView() {
  const [mood, setMood] = useState('')
  const [withinMiles, setWithinMiles] = useState('10')
  const [lat, setLat] = useState('')
  const [lon, setLon] = useState('')
  const [locationError, setLocationError] = useState<string | null>(null)
  const [results, setResults] = useState<Restaurant[]>([])
  const [searched, setSearched] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const useMyLocation = () => {
    if (!('geolocation' in navigator)) {
      setLocationError('Geolocation is not available in this browser.')
      return
    }
    setLocationError(null)
    navigator.geolocation.getCurrentPosition(
      (position) => {
        setLat(position.coords.latitude.toFixed(5))
        setLon(position.coords.longitude.toFixed(5))
      },
      () => {
        setLocationError('Could not get your location. Enter coordinates manually.')
      },
    )
  }

  const handleSearch = async (event: FormEvent) => {
    event.preventDefault()
    setLoading(true)
    setError(null)

    const latNum = Number(lat)
    const lonNum = Number(lon)
    const located =
      lat.trim() !== '' && lon.trim() !== '' && Number.isFinite(latNum) && Number.isFinite(lonNum)

    try {
      const data = await searchRestaurants({
        query: mood.trim(),
        withinMiles: Number(withinMiles),
        ...(located ? { lat: latNum, lon: lonNum } : {}),
      })
      setResults(data)
      setSearched(true)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
      setSearched(true)
    } finally {
      setLoading(false)
    }
  }

  const handleClear = () => {
    setMood('')
    setResults([])
    setSearched(false)
    setError(null)
  }

  return (
    <section>
      <div className="view-header">
        <h2>Mood</h2>
      </div>

      <form className="form-card" onSubmit={handleSearch}>
        <label className="form-field">
          What are you in the mood for?
          <input
            value={mood}
            onChange={(event) => setMood(event.target.value)}
            placeholder="italian, cozy, ramen, Pilsen…"
          />
        </label>

        <div className="search-row">
          <label className="form-field">
            Within
            <select value={withinMiles} onChange={(event) => setWithinMiles(event.target.value)}>
              <option value="5">5 miles</option>
              <option value="10">10 miles</option>
              <option value="25">25 miles</option>
            </select>
          </label>

          <label className="form-field">
            Latitude
            <input
              value={lat}
              onChange={(event) => setLat(event.target.value)}
              placeholder="41.8781"
              inputMode="decimal"
            />
          </label>

          <label className="form-field">
            Longitude
            <input
              value={lon}
              onChange={(event) => setLon(event.target.value)}
              placeholder="-87.6298"
              inputMode="decimal"
            />
          </label>
        </div>

        <div className="form-actions">
          <button type="button" onClick={useMyLocation}>
            Use my location
          </button>
          <button type="submit" disabled={loading || mood.trim() === ''}>
            {loading ? 'Searching…' : 'Find spots'}
          </button>
          {searched && (
            <button type="button" onClick={handleClear}>
              Clear
            </button>
          )}
        </div>

        {locationError && <p className="error">{locationError}</p>}
      </form>

      {error && <p className="error">{error}</p>}

      {searched && !error && results.length === 0 && (
        <p>No spots match — try another mood or widen the distance.</p>
      )}

      {searched && !error && results.length > 0 && (
        <ul className="restaurant-list">
          {results.map((r) => (
            <li className="restaurant-card" key={r.id}>
              <h2>{r.name}</h2>
              <p>
                {r.neighborhood} · {r.cuisine}
                {r.distance_miles !== undefined && (
                  <span className="notes"> · {r.distance_miles.toFixed(1)} mi away</span>
                )}
              </p>
              {r.notes && <p className="notes">{r.notes}</p>}
            </li>
          ))}
        </ul>
      )}

      {!searched && (
        <p className="notes">
          Tell us the vibe — cuisine, neighborhood, a feeling — and optionally how far you'll go.
        </p>
      )}
    </section>
  )
}
