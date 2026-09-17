import { useState } from 'react'
import DatePlansView from './components/DatePlansView'
import RestaurantsView from './components/RestaurantsView'
import './App.css'

type View = 'restaurants' | 'plans'

function App() {
  const [view, setView] = useState<View>('restaurants')

  return (
    <main className="app">
      <h1>DateNight</h1>

      <nav className="tabs">
        <button
          type="button"
          className={view === 'restaurants' ? 'tab active' : 'tab'}
          onClick={() => setView('restaurants')}
        >
          Restaurants
        </button>
        <button
          type="button"
          className={view === 'plans' ? 'tab active' : 'tab'}
          onClick={() => setView('plans')}
        >
          Date Plans
        </button>
      </nav>

      {view === 'restaurants' ? <RestaurantsView /> : <DatePlansView />}
    </main>
  )
}

export default App