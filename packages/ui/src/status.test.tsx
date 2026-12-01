import { Window } from "happy-dom"
const window = new Window()
for (const key of Object.keys(window)) {
  try {
    // @ts-ignore
    globalThis[key] = window[key]
  } catch {
    // ignore readonly
  }
}
// @ts-ignore
globalThis.document = window.document
// @ts-ignore
globalThis.window = window

import { expect, test } from "bun:test"
import { flushSync } from "react-dom"
import { createRoot } from "react-dom/client"
import { isDeliveryStatus, statusLabel, statusTone } from "./status"
import { StatusBadge } from "./status-badge"

test("every delivery status has a tone and a label", () => {
  const statuses = ["pending", "processing", "delivered", "retry_scheduled", "failed"] as const
  for (const status of statuses) {
    expect(statusTone[status]).toBeDefined()
    expect(statusLabel[status]).toBeTruthy()
    expect(isDeliveryStatus(status)).toBe(true)
  }
  expect(isDeliveryStatus("nonsense")).toBe(false)
})

test("failed reads as needs replay in the retry tone", () => {
  expect(statusLabel.failed).toBe("Needs replay")
  expect(statusTone.failed).toBe("retry")
})

test("StatusBadge renders the status copy", () => {
  const container = document.createElement("div")
  document.body.appendChild(container)
  const root = createRoot(container)
  flushSync(() => root.render(<StatusBadge status="retry_scheduled" />))
  expect(container.textContent).toBe("Retrying")
  expect(container.firstElementChild?.className).toContain("text-warning")
})
