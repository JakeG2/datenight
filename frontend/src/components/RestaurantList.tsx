import type { Restaurant } from '../types'

interface RestaurantListProps {
  restaurants: Restaurant[]
  onEdit: (restaurant: Restaurant) => void
  onDelete: (restaurant: Restaurant) => void
}

export default function RestaurantList({
  restaurants,
  onEdit,
  onDelete,
}: RestaurantListProps) {
  return (
    <ul className="restaurant-list">
      {restaurants.map((r) => (
        <li className="restaurant-card" key={r.id}>
          <h2>{r.name}</h2>
          <p>
            {r.neighborhood} · {r.cuisine}
          </p>
          {r.notes && <p className="notes">{r.notes}</p>}
          <div className="card-actions">
            <button type="button" onClick={() => onEdit(r)}>
              Edit
            </button>
            <button type="button" className="danger" onClick={() => onDelete(r)}>
              Delete
            </button>
          </div>
        </li>
      ))}
    </ul>
  )
}