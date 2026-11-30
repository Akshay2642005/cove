"use client"

import { createClient, type Client } from "@cove/api-client"
import { useAuth } from "@clerk/nextjs"
import { createContext, useContext, useMemo, type ReactNode } from "react"

interface ApiContextValue {
  client: Client
  baseUrl: string
}

const ApiContext = createContext<ApiContextValue | null>(null)

export function ApiProvider({ children }: { children: ReactNode }) {
  const { getToken } = useAuth()
  const value = useMemo<ApiContextValue>(() => {
    const baseUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"
    const wrappedGetToken = async () => getToken()
    return {
      baseUrl,
      client: createClient({ baseUrl, getToken: wrappedGetToken }),
    }
  }, [getToken])

  return <ApiContext.Provider value={value}>{children}</ApiContext.Provider>
}

export function useApi(): ApiContextValue {
  const value = useContext(ApiContext)
  if (!value) throw new Error("useApi must be used inside ApiProvider")
  return value
}

export function useProjectClient(projectId: string) {
  const { client } = useApi()
  return useMemo(() => client.forProject(projectId), [client, projectId])
}
