import { useEffect, useState, type FormEvent } from 'react'

type Room = { id: string; name: string }
type Presence = { type: 'room.snapshot' | 'presence.changed'; participants: string[] }

function Lobby() {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function createRoom(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const name = String(new FormData(event.currentTarget).get('name')).trim()
    if (!name) return setError('Enter a room name.')
    setBusy(true)
    setError('')
    try {
      const response = await fetch('/rooms', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name }),
      })
      if (!response.ok) throw new Error()
      const room: Room = await response.json()
      location.assign('/room/' + room.id)
    } catch {
      setError('Could not create the room. Check that the Go server is running.')
      setBusy(false)
    }
  }

  return (
    <form onSubmit={createRoom}>
      <h1>Start a room</h1>
      <p>Open the room link in another tab to see who joins.</p>
      <label htmlFor="name">Room name</label>
      <input id="name" name="name" placeholder="Late night radio" maxLength={80} required />
      <button disabled={busy}>{busy ? 'Creating…' : 'Create room →'}</button>
      {error && <p role="alert">{error}</p>}
    </form>
  )
}

function RoomView({ id }: { id: string }) {
  const [name, setName] = useState('')
  const [members, setMembers] = useState<string[] | null>(null)
  const [error, setError] = useState('')
  const [copyLabel, setCopyLabel] = useState('Copy room link')

  useEffect(() => {
    const controller = new AbortController()
    const { signal } = controller
    let socket: WebSocket | undefined

    async function join() {
      const path = '/rooms/' + id
      try {
        const response = await fetch(path, { signal })
        if (response.status === 404) return setError('This room no longer exists.')
        if (!response.ok) throw new Error()
        const room: Room = await response.json()
        if (signal.aborted) return
        setName(room.name)
        socket = new WebSocket(path + '/ws')
        socket.onmessage = ({ data }) => {
          const event: Presence | { type: 'message.received' } = JSON.parse(data)
          if (event.type === 'room.snapshot' || event.type === 'presence.changed') {
            setMembers(event.participants)
          }
        }
        socket.onclose = () => {
          if (!signal.aborted) setError('Connection lost. Reload to rejoin.')
        }
      } catch {
        if (!signal.aborted) setError('Could not connect. Check the Go server and reload.')
      }
    }

    void join()
    return () => {
      controller.abort()
      socket?.close()
    }
  }, [id])

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(location.href)
      setCopyLabel('Link copied')
    } catch {
      setCopyLabel('Copy the URL from your address bar')
    }
  }

  return (
    <section>
      <h1>{name || 'Room ' + id}</h1>
      {error ? <p role="alert">{error}</p> : members === null ? <p>Joining…</p> : (
        <>
          <p aria-live="polite">{members.length} connected</p>
          <ul>{members.map(member => <li key={member}>{member}</li>)}</ul>
          <button onClick={copyLink}>{copyLabel}</button>
        </>
      )}
      <a href="/">Leave room</a>
    </section>
  )
}

export function App() {
  const id = location.pathname.match(/^\/room\/(r\d+)\/?$/)?.[1]
  return (
    <main>
      <header><strong>Syncroom</strong><small>Local session</small></header>
      <article>
        <div className="sleeve" aria-hidden="true"><div className="record" /></div>
        {id ? <RoomView id={id} /> : <Lobby />}
      </article>
    </main>
  )
}
