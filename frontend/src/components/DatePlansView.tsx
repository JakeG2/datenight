import { useCallback, useEffect, useState } from 'react'
import { createDatePlan, deleteDatePlan, deleteDatePlanStop, listDatePlans, listRestaurants } from '../api'
import DatePlanForm from './DatePlanForm'
import type { DatePlan, DatePlanInput, DatePlanStop, Restaurant } from '../types'

export default function DatePlansView() {
  const [plans, setPlans] = useState<DatePlan[]>([])
  const [restaurants, setRestaurants] = useState<Restaurant[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [showForm, setShowForm] = useState(false)

  const refresh = useCallback(async () => {
    try {
      const [plansData, restaurantsData] = await Promise.all([listDatePlans(), listRestaurants()])
      setPlans(plansData)
      setRestaurants(restaurantsData)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    Promise.all([listDatePlans(), listRestaurants()])
      .then(([plansData, restaurantsData]) => {
        if (cancelled) return
        setPlans(plansData)
        setRestaurants(restaurantsData)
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

  const handleCreate = async (input: DatePlanInput) => {
    await createDatePlan(input)
    setShowForm(false)
    await refresh()
  }

  const handleRemoveStop = async (plan: DatePlan, stop: DatePlanStop) => {
    if (!window.confirm(`Remove ${stop.restaurant_name} from ${plan.title}?`)) {
      return
    }
    try {
      await deleteDatePlanStop(plan.id, stop.id)
      await refresh()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    }
  }

  const handleDeletePlan = async (plan: DatePlan) => {
    if (!window.confirm(`Delete the date plan "${plan.title}"?`)) {
      return
    }
    try {
      await deleteDatePlan(plan.id)
      await refresh()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    }
  }

  return (
    <section>
      <div className="view-header">
        <h2>Date plans</h2>
        {!showForm && (
          <button type="button" onClick={() => setShowForm(true)}>
            New date plan
          </button>
        )}
      </div>

      {showForm && (
        <DatePlanForm
          restaurants={restaurants}
          onSubmit={handleCreate}
          onCancel={() => setShowForm(false)}
        />
      )}

      {loading && <p>Loading date plans…</p>}

      {!loading && error && <p className="error">{error}</p>}

      {!loading && !error && plans.length === 0 && !showForm && (
        <p>No date plans yet.</p>
      )}

      {!loading && !error && plans.length > 0 && (
        <ul className="restaurant-list">
          {plans.map((plan) => (
            <li className="restaurant-card" key={plan.id}>
              <h2>{plan.title}</h2>
              {plan.notes && <p className="notes">{plan.notes}</p>}

              {plan.stops.length === 0 ? (
                <p className="notes">No stops yet.</p>
              ) : (
                <ol className="stops">
                  {plan.stops.map((stop) => (
                    <li key={stop.id}>
                      <span>{stop.restaurant_name}</span>
                      <button type="button" className="danger" onClick={() => handleRemoveStop(plan, stop)}>
                        Remove
                      </button>
                    </li>
                  ))}
                </ol>
              )}

              <div className="card-actions">
                <button type="button" className="danger" onClick={() => handleDeletePlan(plan)}>
                  Delete plan
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}