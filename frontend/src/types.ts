export interface Restaurant {
  id: number
  name: string
  neighborhood: string
  cuisine: string
  notes: string
  created_at: string
  distance_miles?: number
}

export interface RestaurantInput {
  name: string
  neighborhood: string
  cuisine: string
  notes: string
}

export interface RestaurantSearch {
  query: string
  withinMiles: number
  lat?: number
  lon?: number
}

export interface DatePlanStop {
  id: number
  restaurant_id: number
  restaurant_name: string
  position: number
}

export interface DatePlan {
  id: number
  title: string
  notes: string
  stops: DatePlanStop[]
  created_at: string
}

export interface DatePlanInput {
  title: string
  notes: string
  restaurant_ids: number[]
}