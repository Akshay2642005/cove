import type {
  APIKey,
  CreateEndpointInput,
  CreateEventResponse,
  CreateProjectInput,
  CreatedAPIKey,
  DataList,
  Delivery,
  DeliveryAttempt,
  Endpoint,
  EndpointWithSecret,
  EventDetail,
  EventSummary,
  ListDeliveriesParams,
  ListEventsParams,
  ListPage,
  OverviewParams,
  OverviewResponse,
  Paginated,
  ProblemDetails,
  Project,
  ReplayDeliveryResponse,
  Subscription,
  UpdateEndpointInput,
} from "./types"

export interface ClientOptions {
  baseUrl: string
  getToken: () => Promise<string | null>
}

export class ApiError extends Error {
  readonly status: number
  readonly problem: ProblemDetails

  constructor(status: number, problem: ProblemDetails) {
    super(problem.message ?? problem.detail ?? problem.title ?? `Request failed with ${status}`)
    this.name = "ApiError"
    this.status = status
    this.problem = problem
  }
}

function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== "") search.set(key, String(value))
  }
  const encoded = search.toString()
  return encoded ? `?${encoded}` : ""
}

export function createClient({ baseUrl, getToken }: ClientOptions) {
  const root = baseUrl.replace(/\/$/, "")

  async function request<T>(
    path: string,
    init: RequestInit = {},
    projectId?: string,
  ): Promise<T> {
    const token = await getToken()
    const headers = new Headers(init.headers)
    headers.set("Accept", "application/json")
    if (init.body) headers.set("Content-Type", "application/json")
    if (token && !headers.has("Authorization")) headers.set("Authorization", `Bearer ${token}`)
    if (projectId) headers.set("X-Cove-Project", projectId)

    const response = await fetch(`${root}${path}`, { ...init, headers, cache: "no-store" })
    if (response.status === 204) {
      return undefined as T
    }

    const body = await response.text()

    if (!body) {
      throw new ApiError(response.status, { title: "Empty response", status: response.status })
    }
    let parsed: unknown
    if (body) {
      try {
        parsed = JSON.parse(body)
      } catch {
        parsed = undefined
      }
    }

    if (!response.ok) {
      const problem = (parsed ?? {}) as ProblemDetails
      throw new ApiError(response.status, problem)
    }
    if (parsed === undefined) {
      throw new ApiError(response.status, { title: "Empty or invalid response", status: response.status })
    }
    return parsed as T
  }

  const projects = {
    list: () => request<DataList<Project>>("/api/v1/projects"),
    create: (input: CreateProjectInput) =>
      request<Project>("/api/v1/projects", { method: "POST", body: JSON.stringify(input) }),
    get: (id: string) => request<Project>(`/api/v1/projects/${id}`),
  }

  function forProject(projectId: string) {
    const p = (path: string) => `/api/v1${path}`

    return {
      projectId,

      overview: {
        get: (params: OverviewParams = {}) =>
          request<OverviewResponse>(
            p(`/overview${query({ from: params.from, to: params.to })}`),
            {},
            projectId,
          ),
      },

      endpoints: {
        list: (params: ListPage = {}) =>
          request<Paginated<Endpoint>>(
            p(`/endpoints${query({ page: params.page, limit: params.limit })}`),
            {},
            projectId,
          ),
        get: (id: string) => request<Endpoint>(p(`/endpoints/${id}`), {}, projectId),
        create: (input: CreateEndpointInput) =>
          request<EndpointWithSecret>(
            p("/endpoints"),
            { method: "POST", body: JSON.stringify(input) },
            projectId,
          ),
        update: (id: string, input: UpdateEndpointInput) =>
          request<Endpoint>(
            p(`/endpoints/${id}`),
            { method: "PATCH", body: JSON.stringify(input) },
            projectId,
          ),
        remove: (id: string) =>
          request<void>(p(`/endpoints/${id}`), { method: "DELETE" }, projectId),
        rotateSecret: (id: string) =>
          request<EndpointWithSecret>(
            p(`/endpoints/${id}/rotate-secret`),
            { method: "POST" },
            projectId,
          ),
        subscriptions: {
          list: (id: string) =>
            request<DataList<Subscription>>(p(`/endpoints/${id}/subscriptions`), {}, projectId),
          replace: (id: string, eventTypes: string[]) =>
            request<DataList<Subscription>>(
              p(`/endpoints/${id}/subscriptions`),
              { method: "PUT", body: JSON.stringify({ event_types: eventTypes }) },
              projectId,
            ),
          remove: (id: string, subscriptionId: string) =>
            request<void>(
              p(`/endpoints/${id}/subscriptions/${subscriptionId}`),
              { method: "DELETE" },
              projectId,
            ),
        },
      },

      events: {
        list: (params: ListEventsParams = {}) =>
          request<Paginated<EventSummary>>(
            p(`/events${query({ page: params.page, limit: params.limit, type: params.type })}`),
            {},
            projectId,
          ),
        get: (id: string) => request<EventDetail>(p(`/events/${id}`), {}, projectId),
        createWithApiKey: (apiKey: string, event: { type: string; data: unknown }) =>
          request<CreateEventResponse>(
            p("/events"),
            {
              method: "POST",
              body: JSON.stringify(event),
              headers: { Authorization: `Bearer ${apiKey}` },
            },
            projectId,
          ),
      },

      deliveries: {
        list: (params: ListDeliveriesParams = {}) =>
          request<Paginated<Delivery>>(
            p(
              `/deliveries${query({
                status: params.status,
                endpoint_id: params.endpoint_id,
                event_id: params.event_id,
                limit: params.limit,
                offset: params.offset,
              })}`,
            ),
            {},
            projectId,
          ),
        get: (id: string) => request<Delivery>(p(`/deliveries/${id}`), {}, projectId),
        attempts: (id: string) =>
          request<DeliveryAttempt[]>(p(`/deliveries/${id}/attempts`), {}, projectId),
        replay: (id: string) =>
          request<ReplayDeliveryResponse>(
            p(`/deliveries/${id}/replay`),
            { method: "POST" },
            projectId,
          ),
      },

      apiKeys: {
        list: () => request<DataList<APIKey>>(p("/api-keys"), {}, projectId),
        create: (name: string) =>
          request<CreatedAPIKey>(
            p("/api-keys"),
            { method: "POST", body: JSON.stringify({ name }) },
            projectId,
          ),
        remove: (id: string) =>
          request<void>(p(`/api-keys/${id}`), { method: "DELETE" }, projectId),
      },
    }
  }

  return { projects, forProject }
}

export type Client = ReturnType<typeof createClient>
export type ProjectClient = ReturnType<Client["forProject"]>

export * from "./types"
