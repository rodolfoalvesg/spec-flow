import React from "react"
import { download } from "./api"

export function Review({ preview, confirmed, confirm, start, busy }) {
  if (!preview)
    return (
      <div className="empty">
        <svg viewBox="0 0 170 94" width="170" aria-hidden="true">
          <path
            d="M30 47H60Q70 47 70 37V26Q70 16 80 16H134M60 47Q70 47 70 57V68Q70 78 80 78H134"
            fill="none"
            stroke="#91aaa7"
            strokeWidth="2"
            strokeDasharray="4 4"
          />
          {[
            [30, 47],
            [134, 16],
            [134, 78],
          ].map(([x, y], i) => (
            <g key={x + y}>
              <rect
                x={x - 15}
                y={y - 15}
                width="30"
                height="30"
                rx="8"
                fill={i ? "white" : "#137666"}
                stroke="#96c2b8"
              />
              <circle cx={x} cy={y} r="5" fill={i ? "#137666" : "white"} />
            </g>
          ))}
        </svg>
        <h3>Revise antes de executar</h3>
        <p>
          Gere o plano para conferir o destino, a ordem dos cenários e as
          operações de escrita.
        </p>
      </div>
    )

  const { plan, expansion_preview } = preview
  return (
    <>
      <div className="target">
        {plan.target} · Até {plan.requests}{" "}
        {plan.requests === 1 ? "requisição" : "requisições"}
      </div>
      <ol>
        {plan.steps.map((step) => (
          <li key={step.id}>
            <code>{step.method}</code>
            <div>
              <strong>{step.id}</strong>
              {step.depends_on && (
                <small>Depende de {step.depends_on.join(", ")}</small>
              )}
            </div>
            {step.cleanup && <small>Limpeza</small>}
          </li>
        ))}
      </ol>
      {expansion_preview.generated > 0 && (
        <details>
          <summary>
            Expansão · {expansion_preview.generated} casos fora da execução
          </summary>
          {expansion_preview.steps
            .filter((s) => s.source)
            .map((s) => (
              <p key={s.id}>
                {s.source} · {s.mutation}
              </p>
            ))}
        </details>
      )}
      {plan.requires_write && (
        <label className="warning">
          <input
            type="checkbox"
            checked={confirmed}
            disabled={busy}
            onChange={(e) => confirm(e.target.checked)}
          />{" "}
          Autorizo as operações de escrita neste destino.
        </label>
      )}
      <button
        className="primary"
        disabled={busy || (plan.requires_write && !confirmed)}
        onClick={start}
      >
        ▶ Executar plano
      </button>
    </>
  )
}

export function Result({ run, error }) {
  return (
    <>
      <div className="target">
        <strong className={run.status}>{run.status}</strong> · {run.run_id}
      </div>
      {run.status === "RUNNING" ? (
        <p role="status">Execução em andamento…</p>
      ) : (
        <>
          <ol>
            {[...run.scenarios, ...run.cleanup].map((s) => (
              <li key={s.id}>
                <strong>{s.id}</strong>
                <small>
                  {s.http_status ? "HTTP " + s.http_status + " · " : ""}
                  {s.duration_ms} ms
                </small>
                <b className={s.status}>{s.status}</b>
              </li>
            ))}
          </ol>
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
        </>
      )}
    </>
  )
}
