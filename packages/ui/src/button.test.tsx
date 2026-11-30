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
import { createRoot } from "react-dom/client"
import { flushSync } from "react-dom"
import { Button } from "./button"

test("Button renders its children", () => {
  const container = document.createElement("div")
  document.body.appendChild(container)
  const root = createRoot(container)
  flushSync(() => root.render(<Button>Click me</Button>))
  expect(container.textContent).toContain("Click me")
})

test("Button applies variant classes", () => {
  const container = document.createElement("div")
  document.body.appendChild(container)
  const root = createRoot(container)
  flushSync(() => root.render(<Button variant="outline">Outline</Button>))
  const button = container.querySelector("button")
  expect(button).not.toBeNull()
  expect(button?.className).toContain("border-border")
})