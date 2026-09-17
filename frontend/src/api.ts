import type {
  DatePlan,
  DatePlanInput,
  Restaurant,
  RestaurantInput,
  RestaurantSearch,
} from './types'

async function getErrorMessage(res: Response): Promise<string> {
  try {
    const body = await res.json()
    if (body && typeof body.error === 'string') {
      return body.error
    }
  } catch {
    // non-JSON body; fall through to the generic message
  }
  return `Request failed (${res.status})`
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  if (!res.ok) {
    throw new Error(await getErrorMessage(res))
  }
  return res.json() as Promise<T>
}

async function requestNoContent(path: string, init: RequestInit): Promise<void> {
  const res = await fetch(path, init)
  if (!res.ok) {
    throw new Error(await getErrorMessage(res))
  }
}

function jsonBody(method: string, body: unknown): RequestInit {
  return {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }
}

export function listRestaurants(): Promise<Restaurant[]> {
  return request<Restaurant[]>('/api/restaurants')
}

export function searchRestaurants(search: RestaurantSearch): Promise<Restaurant[]> {
  const params = new URLSearchParams()
  if (search.query) {
    params.set('q', search.query)
  }
  if (search.lat !== undefined && search.lon !== undefined) {
    params.set('lat', String(search.lat))
    params.set('lon', String(search.lon))
    params.set('within_miles', String(search.withinMiles))
  }
  return request<Restaurant[]>(`/api/restaurants?${params.toString()}`)
}

export function createRestaurant(input: RestaurantInput): Promise<Restaurant> {
  return request<Restaurant>('/api/restaurants', jsonBody('POST', input))
}

export function updateRestaurant(id: number, input: RestaurantInput): Promise<Restaurant> {
  return request<Restaurant>(`/api/restaurants/${id}`, jsonBody('PUT', input))
}

export function deleteRestaurant(id: number): Promise<void> {
  return requestNoContent(`/api/restaurants/${id}`, { method: 'DELETE' })
}

export function listDatePlans(): Promise<DatePlan[]> {
  return request<DatePlan[]>('/api/date-plans')
}

export function createDatePlan(input: DatePlanInput): Promise<DatePlan> {
  return request<DatePlan>('/api/date-plans', jsonBody('POST', input))
}

export function updateDatePlan(id: number, input: DatePlanInput): Promise<DatePlan> {
  return request<DatePlan>(`/api/date-plans/${id}`, jsonBody('PUT', input))
}

export function deleteDatePlan(id: number): Promise<void> {
  return requestNoContent(`/api/date-plans/${id}`, { method: 'DELETE' })
}

export function deleteDatePlanStop(planId: number, stopId: number): Promise<void> {
  return requestNoContent(`/api/date-plans/${planId}/stops/${stopId}`, { method: 'DELETE' })
}