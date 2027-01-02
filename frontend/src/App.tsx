import { Route, Routes } from 'react-router-dom'
import { Lobby } from './pages/Lobby'
import { RoomPage } from './pages/RoomPage'

export function App() {
  return (
    <main>
      <header>
        <strong>Syncroom</strong>
        <small>Local session</small>
      </header>
      <article>
        <div className="sleeve" aria-hidden="true">
          <div className="record" />
        </div>
        <Routes>
          <Route path="/" element={<Lobby />} />
          <Route path="/room/:id" element={<RoomPage />} />
        </Routes>
      </article>
    </main>
  )
}
