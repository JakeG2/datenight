export interface Restaurant {
  id: number
  name: string
  neighborhood: string
  cuisine: string
  notes: string
  created_at: string
}

export interface RestaurantInput {
  name: string
  neighborhood: string
  cuisine: string
  notes: string
}