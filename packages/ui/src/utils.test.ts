import { expect, test } from "bun:test"
import { cn } from "../lib/utils"

test("cn merges class names", () => {
  expect(cn("foo", "bar")).toBe("foo bar")
})

test("cn drops falsy values", () => {
  expect(cn("foo", false && "bar", undefined, null, "baz")).toBe("foo baz")
})

test("cn resolves tailwind conflicts", () => {
  expect(cn("px-2", "px-4")).toBe("px-4")
})