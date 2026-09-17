import { useState } from 'react'
import DatePlansView from './components/DatePlansView'
import MoodView from './components/MoodView'
import RestaurantsView from './components/RestaurantsView'
import './App.css'

type View = 'restaurants' | 'plans' | 'mood'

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
        <button
          type="button"
          className={view === 'mood' ? 'tab active' : 'tab'}
          onClick={() => setView('mood')}
        >
          Mood
        </button>
      </nav>

      {view === 'restaurants' && <RestaurantsView />}
      {view === 'plans' && <DatePlansView />}
      {view === 'mood' && <MoodView />}
    </main>
  )
}

export default App