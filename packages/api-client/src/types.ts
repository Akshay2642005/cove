export interface Project {
  id: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface Endpoint {
  id: string;
  project_id: string;
  url: string;
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface EndpointWithSecret extends Endpoint {
  secret: string;
}

export interface Subscription {
  id: string;
  endpoint_id: string;
  event_type: string;
  created_at: string;
}

export interface EventSummary {
  id: string;
  project_id: string;
  type: string;
  idempotency_key?: string;
  created_at: string;
}

export interface DeliverySummary {
  id: string;
  endpoint_id: string;
  status: DeliveryStatus;
  created_at: string;
}

export interface EventDetail extends EventSummary {
  payload: unknown;
  deliveries: DeliverySummary[];
}

export type DeliveryStatus =
  | "pending"
  | "processing"
  | "delivered"
  | "retry_scheduled"
  | "failed";

export interface Delivery {
  id: string;
  event_id: string;
  endpoint_id: string;
  status: DeliveryStatus;
  attempts: number;
  next_attempt_at?: string;
  last_response_code?: number;
  last_error?: string;
  delivered_at?: string;
  created_at: string;
  updated_at: string;
  replay_of_delivery_id?: string;
}

export interface DeliveryAttempt {
  id: string;
  delivery_id: string;
  attempt_number: number;
  response_status?: number;
  response_body?: string;
  duration_ms: number;
  error?: string;
  attempted_at: string;
  is_replay: boolean;
}

export interface APIKey {
  id: string;
  name: string;
  key_prefix: string;
  created_at: string;
  revoked_at?: string;
}

export interface CreatedAPIKey extends APIKey {
  key: string;
}

export interface Paginated<T> {
  data: T[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}

export interface DataList<T> {
  data: T[];
}

export interface CreateEventResponse {
  id: string;
  project_id: string;
  type: string;
  created_at: string;
  deliveries_created: number;
}

export interface ReplayDeliveryResponse {
  delivery_id: string;
  original_delivery_id: string;
  status: DeliveryStatus;
}

export interface ProblemDetails {
  type?: string;
  title?: string;
  status?: number;
  detail?: string;
  instance?: string;
  code?: string;
  message?: string;
  errors?: Array<{ field: string; error: string }>;
  action?: string;
}

export interface CreateProjectInput {
  name: string;
}

export interface CreateEndpointInput {
  url: string;
  enabled?: boolean;
}

export interface UpdateEndpointInput {
  url?: string;
  enabled?: boolean;
}

export interface ListPage {
  page?: number;
  limit?: number;
}

export interface ListEventsParams extends ListPage {
  type?: string;
}

export interface ListDeliveriesParams {
  status?: DeliveryStatus;
  endpoint_id?: string;
  event_id?: string;
  limit?: number;
  offset?: number;
}
