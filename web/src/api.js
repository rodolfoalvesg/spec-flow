const fragment = location.hash.slice(1)
if (fragment) {
  sessionStorage.setItem("flowspec", fragment)
  history.replaceState(null, "", location.pathname)
}

export const auth = () => ({
  "X-FlowSpec-Token": sessionStorage.getItem("flowspec") || "",
})

export async function api(path, body) {
  const response = await fetch("/api/v1/" + path, {
    method: body ? "POST" : "GET",
    headers: {
      "Content-Type": "application/json",
      ...auth(),
    },
    body: JSON.stringify(body),
  })

  if (response.status === 401)
    throw Error("Abra o link completo exibido pelo comando flowspec start.")
  const data =
    response.ok && response.headers.get("content-type")?.includes("xml")
      ? await response.text()
      : await response.json()
  if (!response.ok) throw Error(data.detail || "Falha na API local.")

  return data
}

export async function download(id, format) {
  const data = await api("runs/" + id + "/report?format=" + format)
  const xml = format === "junit"
  const blob = new Blob([xml ? data : JSON.stringify(data, null, 2)], {
    type: xml ? "application/xml" : "application/json",
  })
  const link = document.createElement("a")
  link.href = URL.createObjectURL(blob)
  link.download = id + (xml ? ".xml" : ".json")
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
