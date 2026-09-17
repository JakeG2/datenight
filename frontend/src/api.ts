import type { Restaurant, RestaurantInput } from './types'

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

export async function listRestaurants(): Promise<Restaurant[]> {
  const res = await fetch('/api/restaurants')
  if (!res.ok) {
    throw new Error(await getErrorMessage(res))
  }
  return res.json()
}

export async function createRestaurant(input: RestaurantInput): Promise<Restaurant> {
  const res = await fetch('/api/restaurants', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) {
    throw new Error(await getErrorMessage(res))
  }
  return res.json()
}

export async function updateRestaurant(id: number, input: RestaurantInput): Promise<Restaurant> {
  const res = await fetch(`/api/restaurants/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!res.ok) {
    throw new Error(await getErrorMessage(res))
  }
  return res.json()
}

export async function deleteRestaurant(id: number): Promise<void> {
  const res = await fetch(`/api/restaurants/${id}`, { method: 'DELETE' })
  if (!res.ok) {
    throw new Error(await getErrorMessage(res))
  }
}