import type { Restaurant } from './types'

export async function listRestaurants(): Promise<Restaurant[]> {
  const res = await fetch('/api/restaurants')
  if (!res.ok) {
    throw new Error(`Failed to load restaurants (${res.status})`)
  }
  return res.json()
}