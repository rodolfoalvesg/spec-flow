import React, { useRef } from "react"

export const sample = `version: '1.0'
name: Saúde da API
scenarios:
  - id: health
    name: Consultar disponibilidade
    request:
      method: GET
      path: /health
    assertions:
      - type: status
        value: 200`

export const local = `name: Local
base_url: http://127.0.0.1:8080
allow_loopback: true
disposable: true
headers: {}
allowed_secrets: []`

export function Editor({ label, text, change, error, disabled }) {
  const lines = useRef()
  const upload = useRef()

  async function load(event) {
    const file = event.target.files[0]
    event.target.value = ""
    if (!file) return
    if (file.size > 1048576) return error("O arquivo excede 1 MiB.")

    try {
      change(await file.text())
    } catch {
      error("Não foi possível ler o arquivo.")
    }
  }

  return (
    <div className="editor">
      <div className="filebar">
        <span>
          <b>≡</b> {label}.yaml
        </span>
        <input
          hidden
          ref={upload}
          type="file"
          accept=".yaml,.yml,.json"
          onChange={load}
          aria-label={"Arquivo de " + label}
        />
        <button disabled={disabled} onClick={() => upload.current.click()}>
          ↑ Importar arquivo
        </button>
      </div>
      <div className="source">
        <pre ref={lines} aria-hidden="true">
          {text
            .split("\n")
            .map((_, i) => i + 1)
            .join("\n")}
        </pre>
        <textarea
          disabled={disabled}
          aria-label={label}
          spellCheck="false"
          wrap="off"
          value={text}
          onScroll={(e) => (lines.current.scrollTop = e.target.scrollTop)}
          onChange={(e) => change(e.target.value)}
        />
      </div>
    </div>
  )
}
