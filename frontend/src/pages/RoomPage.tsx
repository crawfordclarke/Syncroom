import { Link, useParams } from 'react-router-dom'

export function RoomPage() {
  const { id } = useParams()

  return (
    <section>
      <h1>Room {id}</h1>
      <Link to="/">Back to lobby</Link>
    </section>
  )
}
