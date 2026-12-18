import React, { useState } from "react"
import { api, download } from "./api"

function Scenario({ node, step }) {
  const status = step?.status || "PENDING"
  return (
    <details className="scenario">
      <summary>
        <code>{node.method}</code> <strong>{node.id}</strong>
        <b className={status}>{status}</b>
      </summary>
      <div className="evidence">
        <small>
          {node.cleanup ? "Limpeza" : "Cenário"} ·{" "}
          {node.depends_on?.length
            ? "Depende de " + node.depends_on.join(", ")
            : "Sem dependências"}
        </small>
        {step?.duration_ms != null && (
          <p>
            {step.http_status ? "HTTP " + step.http_status + " · " : ""}
            {step.duration_ms} ms
          </p>
        )}
        {step?.assertions?.map((rule) => (
          <div className="assertion" key={rule.index}>
            <strong>
              {rule.index + 1}. {rule.type}
            </strong>{" "}
            <b className={rule.status}>{rule.status}</b>
            {rule.expected && (
              <small>
                Esperado: {rule.expected} · Observado: {rule.observed}
              </small>
            )}
          </div>
        ))}
        {status === "BLOCKED" && <p>Uma dependência não foi aprovada.</p>}
        {status === "SKIPPED" && <p>Variável de limpeza indisponível.</p>}
      </div>
    </details>
  )
}

export function Result({ run, error }) {
  const [stopping, stop] = useState(false)
  const active = run.status === "RUNNING"
  const steps = new Map(
    [...run.scenarios, ...run.cleanup].map((step) => [step.id, step]),
  )
  run.events?.forEach((step, id) => {
    if (!steps.has(id)) steps.set(id, step)
  })

  const counts = {}
  let done = 0
  for (const node of run.plan) {
    const status = steps.get(node.id)?.status
    if (!status || status === "RUNNING") continue
    done++
    if (!node.cleanup) counts[status] = (counts[status] || 0) + 1
  }

  const statuses = ["PASSED", "FAILED", "ERROR", "BLOCKED"]
  if (counts.CANCELLED) statuses.push("CANCELLED")

  async function cancel() {
    stop(true)
    try {
      await api("runs/" + run.run_id + "/cancel", {})
    } catch (err) {
      error(err.message)
      stop(false)
    }
  }

  return (
    <>
      <div className="target">
        <strong className={run.status}>{run.status}</strong> · {run.run_id}
        {run.error_code && <small> · {run.error_code}</small>}
      </div>
      <div role="status" className="progress">
        <span>
          {active && run.reconnecting
            ? "Reconectando…"
            : stopping && active
              ? "Cancelando e verificando a limpeza…"
              : "Etapas concluídas"}
        </span>
        <strong>
          {done} / {run.plan.length}
        </strong>
      </div>
      <progress
        aria-label="Progresso da execução"
        value={done}
        max={run.plan.length || 1}
      />
      <div className="counts">
        {statuses.map((status) => (
          <div key={status}>
            <strong className={status}>{counts[status] || 0}</strong>
            {status}
          </div>
        ))}
      </div>
      {active && run.cancellable && (
        <button className="cancel" onClick={cancel} disabled={stopping}>
          Cancelar execução
        </button>
      )}
      <div className="steps">
        {run.plan.map((node) => (
          <Scenario key={node.id} node={node} step={steps.get(node.id)} />
        ))}
      </div>
      {!active && (
        <div className="row">
          {["json", "junit"].map((f) => (
            <button
              key={f}
              onClick={() =>
                download(run.run_id, f).catch((e) => error(e.message))
              }
            >
              ↓ {f === "json" ? "JSON" : "JUnit"}
            </button>
          ))}
        </div>
      )}
    </>
  )
}
