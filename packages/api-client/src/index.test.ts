import { afterEach, expect, mock, test } from "bun:test"
import { ApiError, createClient } from "./index"

const originalFetch = globalThis.fetch

afterEach(() => {
  globalThis.fetch = originalFetch
})

test("projects.list builds the URL and sends the bearer token", async () => {
  const fetchMock = mock(async () => new Response(JSON.stringify({ data: [] }), { status: 200 }))
  globalThis.fetch = fetchMock as unknown as typeof fetch

  const client = createClient({ baseUrl: "http://localhost:8080/", getToken: async () => "tok" })
  await client.projects.list()

  const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
  expect(url).toBe("http://localhost:8080/api/v1/projects")
  expect(new Headers(init.headers).get("Authorization")).toBe("Bearer tok")
})

test("project-scoped requests carry X-Cove-Project", async () => {
  const fetchMock = mock(async () => new Response(JSON.stringify({ data: [] }), { status: 200 }))
  globalThis.fetch = fetchMock as unknown as typeof fetch

  const client = createClient({ baseUrl: "http://localhost:8080", getToken: async () => null })
  await client.forProject("proj-1").endpoints.list()

  const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
  expect(url).toBe("http://localhost:8080/api/v1/endpoints")
  expect(new Headers(init.headers).get("X-Cove-Project")).toBe("proj-1")
})

test("overview.get forwards the range and project header", async () => {
  const fetchMock = mock(
    async () =>
      new Response(
        JSON.stringify({
          from: "2026-01-01T00:00:00Z",
          to: "2026-01-08T00:00:00Z",
          totals: {},
        }),
        { status: 200 },
      ),
  )
  globalThis.fetch = fetchMock as unknown as typeof fetch

  const client = createClient({ baseUrl: "http://localhost:8080", getToken: async () => null })
  await client.forProject("proj-1").overview.get({ from: "2026-01-01T00:00:00Z", to: "2026-01-08T00:00:00Z" })

  const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
  expect(url).toBe(
    "http://localhost:8080/api/v1/overview?from=2026-01-01T00%3A00%3A00Z&to=2026-01-08T00%3A00%3A00Z",
  )
  expect(new Headers(init.headers).get("X-Cove-Project")).toBe("proj-1")
})

test("204 responses resolve to undefined", async () => {
  const fetchMock = mock(async () => new Response(null, { status: 204 }))
  globalThis.fetch = fetchMock as unknown as typeof fetch

  const client = createClient({ baseUrl: "http://localhost:8080", getToken: async () => null })
  const result = await client.forProject("p").apiKeys.remove("key-1")
  expect(result).toBeUndefined()
})

test("non-2xx responses throw ApiError with problem details", async () => {
  const fetchMock = mock(
    async () =>
      new Response(JSON.stringify({ title: "Bad request", detail: "nope", status: 400 }), {
        status: 400,
      }),
  )
  globalThis.fetch = fetchMock as unknown as typeof fetch

  const client = createClient({ baseUrl: "http://localhost:8080", getToken: async () => null })
  let thrown: unknown
  try {
    await client.projects.get("missing")
  } catch (error) {
    thrown = error
  }
  expect(thrown).toBeInstanceOf(ApiError)
  const apiError = thrown as ApiError
  expect(apiError.status).toBe(400)
  expect(apiError.problem.detail).toBe("nope")
})
