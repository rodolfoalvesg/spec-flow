import { api, auth } from "./api"

function decodeFrame(frame) {
  const fields = {}
  for (const line of frame.split("\n")) {
    const colon = line.indexOf(":")
    if (colon > 0) fields[line.slice(0, colon)] = line.slice(colon + 1).trim()
  }

  if (!fields.data) return null

  return {
    id: Number(fields.id),
    type: fields.event,
    data: JSON.parse(fields.data),
  }
}

async function readStream(response, state, update) {
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
  let pending = ""

  try {
    while (true) {
      const { done, value } = await reader.read()
      if (done) return false

      const frames = (pending + value).replaceAll("\r\n", "\n").split("\n\n")
      pending = frames.pop()

      for (const frame of frames) {
        const event = decodeFrame(frame)
        if (!event || event.id <= state.cursor) continue
        if (event.id !== state.cursor + 1) return false

        state.cursor = event.id
        if (event.type === "run.finished") return true

        const step = event.data
        if (!step.scenario_id) continue

        state.steps.set(step.scenario_id, { ...step, id: step.scenario_id })
        update({ events: new Map(state.steps), reconnecting: false })
      }
    }
  } finally {
    await reader.cancel().catch(() => {})
  }
}

export async function followRun(id, setRun) {
  const path = "runs/" + id
  const initial = await api(path)
  setRun(initial)
  if (initial.status !== "RUNNING") return

  const state = { cursor: 0, steps: new Map() }
  const update = (changes) => setRun((run) => ({ ...run, ...changes }))
  let attempts = 0

  while (true) {
    const previous = state.cursor
    let response

    try {
      response = await fetch("/api/v1/" + path + "/events", {
        headers: {
          ...auth(),
          Accept: "text/event-stream",
          "Last-Event-ID": String(state.cursor),
        },
      })
      if (
        response.status === 204 ||
        (response.ok && (await readStream(response, state, update)))
      )
        break
    } catch {
      // A dropped connection resumes after the last complete event.
    }

    if (response?.status === 401 || response?.status === 403)
      throw Error("Sessão expirada. Abra o link do terminal.")
    if (state.cursor !== previous) attempts = 0
    if (++attempts > 6) {
      const current = await api(path)
      setRun(current)
      if (current.status === "RUNNING")
        throw Error("Conexão interrompida. Retome pelo histórico.")
      return
    }

    update({ reconnecting: true })
    await new Promise((resolve) =>
      setTimeout(resolve, Math.min(400 * 2 ** attempts, 5000)),
    )
  }

  setRun(await api(path))
}
