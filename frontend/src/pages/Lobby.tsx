import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'

interface Room {
  id: string
  name: string
}

export function Lobby() {
  const navigate = useNavigate()
  const [roomName, setRoomName] = useState('')
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState('')
  const isDisabled = roomName.trim() === '' || isLoading

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (isDisabled) return

    setIsLoading(true)
    setError('')

    try {
      const response = await fetch('/rooms', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: roomName.trim() }),
      })

      if (!response.ok) {
        setError('Failed to create room')
        return
      }

      const room: Room = await response.json()
      navigate('/room/' + room.id)
    } catch {
      setError('Unable to connect to server')
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <form onSubmit={handleSubmit}>
      <h1>Start a room</h1>
      <p>Choose a name for your listening room.</p>
      <label htmlFor="name">Room name</label>
      <input
        id="name"
        name="name"
        placeholder="Late night radio"
        maxLength={80}
        value={roomName}
        onChange={(e) => setRoomName(e.target.value)}
      />
      <button type="submit" disabled={isDisabled}>
        {isLoading ? 'Creating...' : 'Create room'}
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  )
}
