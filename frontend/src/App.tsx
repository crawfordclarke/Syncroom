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
        <section>
          <h1>Start a room</h1>
          <p>Choose a name for your listening room.</p>
          <label htmlFor="name">Room name</label>
          <input id="name" name="name" placeholder="Late night radio" maxLength={80} />
          {/* enable room creation once the form is connected */}
          <button disabled>Create room →</button>
        </section>
      </article>
    </main>
  )
}
