import type { DeliveryStatus } from "@cove/api-client"

export type StatusTone = "ok" | "retry" | "danger" | "queued" | "accent" | "neutral"

/**
 * One source of truth for how a delivery status is coloured and worded, so a
 * status never reads amber in one place and red in another.
 */
export const statusTone: Record<DeliveryStatus, StatusTone> = {
  pending: "queued",
  processing: "accent",
  delivered: "ok",
  retry_scheduled: "retry",
  failed: "retry",
}

export const statusLabel: Record<DeliveryStatus, string> = {
  pending: "Queued",
  processing: "Sending",
  delivered: "Delivered",
  retry_scheduled: "Retrying",
  failed: "Needs replay",
}

export function isDeliveryStatus(value: string): value is DeliveryStatus {
  return value in statusTone
}
