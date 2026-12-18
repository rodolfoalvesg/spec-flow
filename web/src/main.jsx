import React, { useState, useEffect } from "react"
import { createRoot } from "react-dom/client"
import { api } from "./api"
import { Editor, local, sample } from "./Editor"
import { Review, Result } from "./Review"
import "./style.css"

function App() {
  const [profiles, setProfiles] = useState([])
  const [selected, select] = useState("")
  const [config, setConfig] = useState(local)
  const [edit, setEdit] = useState(false)
  const [yaml, setYaml] = useState(sample)
  const [recent, setRecent] = useState([])
  const [plan, setPlan] = useState(null)
  const [confirmed, confirm] = useState(false)
  const [run, setRun] = useState(null)
  const [runs, setRuns] = useState([])
  const [busy, setBusy] = useState(false)
  const [error, warn] = useState("")

  async function task(action) {
    warn("")
    setBusy(true)
    try {
      await action()
    } catch (err) {
      warn(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function refresh() {
    setRuns((await api("runs?limit=10")).items)
  }

  useEffect(() => {
    task(async () => {
      const items = await api("environments")
      setProfiles(items)
      select(items[0]?.id || "")
      setEdit(!items.length)
      await refresh()
    })
  }, [])

  function reset() {
    setPlan(null)
    setRun(null)
    confirm(false)
    warn("")
  }

  function change(text) {
    reset()
    setYaml(text)
  }

  async function save() {
    const item = await api("environments", { yaml: config })
    setProfiles([...profiles, item])
    select(item.id)
    setEdit(false)
    reset()
  }

  async function preview() {
    reset()
    const doc = await api("manifests", { yaml })
    const prepared = await api("plans", {
      manifest_id: doc.id,
      environment_id: selected,
    })
    setPlan(prepared)
    const title = yaml.match(/^name:\s*(.+)$/m)?.[1]?.slice(0, 40)
    setRecent(
      [
        { id: doc.id, yaml, title },
        ...recent.filter((d) => d.id !== doc.id),
      ].slice(0, 5),
    )
  }

  async function follow(id) {
    reset()
    let result
    do {
      result = await api("runs/" + id)
      setRun(result)
      if (result.status === "RUNNING")
        await new Promise((resolve) => setTimeout(resolve, 650))
    } while (result.status === "RUNNING")
    await refresh()
  }

  async function execute() {
    const { run_id } = await api("runs", {
      plan_id: plan.plan_id,
      confirm_write: confirmed,
    })
    await follow(run_id)
  }

  return (
    <>
      <header>
        <div className="wrap row">
          <div className="brand">
            <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true">
              <rect width="32" height="32" rx="9" fill="#126f61" />
              <path
                d="M9 24V10H24M9 17H19"
                stroke="white"
                strokeWidth="3"
                fill="none"
              />
              <circle cx="21" cy="17" r="3" fill="#a4f0c2" />
            </svg>
            FlowSpec
          </div>
          <a
            href="#history"
            onClick={(e) => {
              e.preventDefault()
              document.getElementById("history").scrollIntoView()
            }}
          >
            Histórico
          </a>
          <span className="local">● Local</span>
        </div>
      </header>
      <main className="wrap">
        <div className="top">
          <div>
            <h1>Testes de API</h1>
            <p>Importe ou edite um manifesto YAML e revise as requisições.</p>
          </div>
          <div className="row">
            <select
              disabled={busy}
              aria-label="Ambiente"
              value={selected}
              onChange={(e) => {
                reset()
                select(e.target.value)
              }}
            >
              {!profiles.length && <option value="">Sem ambiente</option>}
              {profiles.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name} · {p.target}
                </option>
              ))}
            </select>
            <button disabled={busy} onClick={() => setEdit(!edit)}>
              {edit ? "Fechar" : "+ Ambiente"}
            </button>
          </div>
        </div>
        {error && (
          <div className="error" role="alert">
            {error}
          </div>
        )}
        {edit && (
          <section className="profile">
            <div>
              <h2>Novo ambiente</h2>
              <p>
                Confira o perfil de exemplo ou importe um arquivo. Os ambientes
                ficam disponíveis durante esta sessão.
              </p>
              <p>
                Para autorizar segredos, inicie o servidor com{" "}
                <code>--env</code>.
              </p>
              <button
                className="primary"
                disabled={busy}
                onClick={() => task(save)}
              >
                Usar ambiente
              </button>
            </div>
            <Editor
              label="ambiente"
              text={config}
              change={setConfig}
              error={warn}
              disabled={busy}
            />
          </section>
        )}
        <div className="columns">
          <section>
            <div className="row title">
              <h2>Manifesto</h2>
              {recent.length > 0 && (
                <select
                  value=""
                  disabled={busy}
                  aria-label="Manifestos recentes"
                  onChange={(e) =>
                    change(recent.find((r) => r.id === e.target.value).yaml)
                  }
                >
                  <option disabled value="">
                    Recentes
                  </option>
                  {recent.map((r) => (
                    <option key={r.id} value={r.id}>
                      {r.title || r.id.slice(0, 10)}
                    </option>
                  ))}
                </select>
              )}
            </div>
            <Editor
              label="manifesto"
              text={yaml}
              change={change}
              error={warn}
              disabled={busy}
            />
            <div className="action row">
              <small>O plano não envia requisições à API alvo.</small>
              <button
                className="primary"
                disabled={busy || !selected || !yaml.trim() || edit}
                onClick={() => task(preview)}
              >
                Gerar plano →
              </button>
            </div>
          </section>
          <section className="review">
            <h2>{run ? "Resultado" : "Plano de execução"}</h2>
            {run ? (
              <Result run={run} error={warn} />
            ) : (
              <Review
                preview={plan}
                confirmed={confirmed}
                confirm={confirm}
                busy={busy || edit}
                start={() => task(execute)}
              />
            )}
          </section>
        </div>
        <section id="history">
          <div className="row title">
            <h2>Histórico recente</h2>
            <button disabled={busy} onClick={() => task(refresh)}>
              ↻ Atualizar
            </button>
          </div>
          {!runs.length && <p>Nenhuma execução registrada.</p>}
          {runs.map((r) => (
            <button
              className="history"
              disabled={busy}
              key={r.id}
              onClick={() => task(() => follow(r.id))}
            >
              <b className={r.status}>{r.status}</b>
              <code>{r.id}</code>
              <span>{new Date(r.started_at).toLocaleString("pt-BR")} →</span>
            </button>
          ))}
        </section>
      </main>
    </>
  )
}

createRoot(document.getElementById("root")).render(<App />)
