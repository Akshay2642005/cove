export type PostBlock =
  | { type: "h2"; text: string }
  | { type: "h3"; text: string }
  | { type: "p"; text: string }
  | { type: "code"; lang?: string; text: string }
  | { type: "ul"; items: string[] }
  | { type: "quote"; text: string };

export type Post = {
  slug: string;
  tag: string;
  date: string;
  title: string;
  excerpt: string;
  readingTime: string;
  blocks: PostBlock[];
};

export const posts: Post[] = [
  {
    slug: "transactional-outbox",
    tag: "Architecture",
    date: "Nov 2026",
    title: "Designing a transactional outbox",
    excerpt:
      "Why the database is the source of truth, Redis is only the transport, and a committed event can never be lost to a broker outage.",
    readingTime: "6 min read",
    blocks: [
      {
        type: "p",
        text: "The first rule of reliable delivery is that you never acknowledge an event before it is durably persisted. The second rule is that a database transaction and a Redis enqueue are not the same transaction. Cove is built on that gap.",
      },
      { type: "h2", text: "The naive version that loses events" },
      {
        type: "p",
        text: "The obvious implementation writes the event to PostgreSQL, then calls the queue client to enqueue a delivery task. Two separate operations, two separate failure domains. If the database commits but Redis is unreachable, the event exists but nothing will ever deliver it. If Redis accepts the task but the process crashes before the database commits, you have a task pointing at an event that was never saved.",
      },
      {
        type: "p",
        text: "Neither ordering fixes both. Committing first loses work on a broker outage. Enqueuing first fabricates work on a database failure. The only way to make the two steps agree is to stop treating them as two steps.",
      },
      { type: "h2", text: "One transaction, three writes" },
      {
        type: "p",
        text: "Inside a single PostgreSQL transaction, Cove writes three things: the event, one delivery record per matching endpoint, and one outbox message per delivery. All three commit together or none of them do. The HTTP response returns 202 only after that commit succeeds.",
      },
      {
        type: "code",
        lang: "sql",
        text: "BEGIN;\n\nINSERT INTO events (id, project_id, event_type, payload, idempotency_key)\nVALUES ($1, $2, $3, $4, $5);\n\nINSERT INTO deliveries (id, event_id, endpoint_id, status)\nVALUES ($6, $1, $7, 'pending');\n\nINSERT INTO outbox_messages (id, aggregate_id, message_type, payload, status)\nVALUES ($8, $6, 'delivery', $9, 'pending');\n\nCOMMIT;",
      },
      {
        type: "p",
        text: "Notice what is not in this transaction: anything talking to Redis. The queue is intentionally absent from the commit path. That is the point of the pattern. PostgreSQL is the source of truth; Redis is only the transport.",
      },
      { type: "h2", text: "The dispatcher is a relay, not a decision maker" },
      {
        type: "p",
        text: "A separate dispatcher process polls for outbox rows still in pending status and enqueues the corresponding Asynq task. On success it marks the row dispatched. The dispatcher owns no business logic: it does not decide whether to deliver, retry, or dead-letter. It only moves committed work from one durable store to another.",
      },
      {
        type: "ul",
        items: [
          "If Redis is down, the outbox row stays pending. The dispatcher retries on its next pass.",
          "If the dispatcher crashes mid-flight, the row is still pending and will be picked up again.",
          "If the same row is enqueued twice, the worker handles it, because workers always re-check persisted state.",
        ],
      },
      {
        type: "quote",
        text: "A committed event must remain recoverable if Redis is unavailable. The database is the source of truth. Redis is the task transport, not the authoritative delivery state.",
      },
      { type: "h2", text: "Why workers must be paranoid" },
      {
        type: "p",
        text: "At-least-once delivery means a task can be delivered more than once. A worker can finish the HTTP request, crash before persisting success, and have the same task retried. So before doing any work, the worker loads the delivery row and checks its status. If it is already delivered, the task is a no-op. If it is processing, the worker either skips or reclaims it based on timing. The persisted state, not the queue, decides what happens.",
      },
      { type: "h3", text: "Idempotency keys on the way in" },
      {
        type: "p",
        text: "Ingestion also supports idempotency keys. Publishing the same event twice with the same key returns the original event instead of creating a duplicate. That protects producers from their own retries, which is a different problem from protecting consumers from delivery retries, but both matter.",
      },
      { type: "h2", text: "What this buys you" },
      {
        type: "p",
        text: "The result is a system where a broker outage degrades delivery latency but never loses accepted events. Every committed event has a durable row waiting to be relayed. Every relay is repeatable. Every worker decision is grounded in the database. The queue becomes a performance optimization, not a correctness dependency.",
      },
    ],
  },
  {
    slug: "retry-policies",
    tag: "Reliability",
    date: "Nov 2026",
    title: "Retry policies that don't melt your endpoint",
    excerpt:
      "Eight attempts, 5s to 1h, and jitter — how the backoff curve is chosen, and where queue retries and delivery retries stop overlapping.",
    readingTime: "7 min read",
    blocks: [
      {
        type: "p",
        text: "Retries are where webhook systems either recover gracefully or accidentally take down the very endpoints they are trying to reach. The goal is not to retry as fast as possible. The goal is to retry as patiently as possible without ever losing the event.",
      },
      { type: "h2", text: "The default curve" },
      {
        type: "p",
        text: "Cove ships with a single default retry policy for every delivery: up to eight attempts, an initial delay of five seconds, exponential backoff, a maximum delay of one hour, and bounded random jitter. The curve is deliberately conservative. Early retries are close together so a blip does not cost minutes, but the ceiling stops a stuck endpoint from being hammered indefinitely.",
      },
      {
        type: "code",
        lang: "text",
        text: "attempt 1  ->  0s     (immediate)\nattempt 2  ->  5s\nattempt 3  ->  15s\nattempt 4  ->  45s\nattempt 5  ->  2m 15s\nattempt 6  ->  6m 45s\nattempt 7  ->  20m 15s\nattempt 8  ->  1h 1m  (capped at 1h, then dead-lettered)",
      },
      {
        type: "p",
        text: "The exact numbers matter less than the shape. What matters is that the curve is persisted on the delivery row, not held in a worker's memory. A worker restart, a redeploy, or a crash does not reset the schedule, because the schedule lives in the database.",
      },
      { type: "h2", text: "What gets retried" },
      {
        type: "p",
        text: "Not every failure deserves another attempt. Cove retries transient failures and gives up on permanent ones, so a misconfigured endpoint does not burn through eight attempts pretending to be a network problem.",
      },
      {
        type: "ul",
        items: [
          "Retried: connection failures, network timeouts, HTTP 408, HTTP 429, and any 5xx response.",
          "Permanent by default: other 4xx responses, where the endpoint is telling you the request itself is wrong.",
          "Always recorded: every attempt, successful or not, is written to delivery_attempts with status, body, duration, and error.",
        ],
      },
      {
        type: "p",
        text: "HTTP 429 is retried but should ideally respect a Retry-After header when one is present. That is a documented enhancement rather than a hard requirement for the MVP, and the backoff curve already provides a safe floor.",
      },
      { type: "h2", text: "Two retry layers, one source of truth" },
      {
        type: "p",
        text: "This is the part that trips people up. Asynq has its own retry mechanism: a task can fail and be re-enqueued with its own backoff. Cove also has a delivery-level retry: a delivery row carries next_attempt_at and an attempt counter. If both run independently, you get two overlapping retry systems fighting over the same work.",
      },
      {
        type: "p",
        text: "Cove resolves this by making the database the single authority. The worker does not rely on Asynq's automatic retries for delivery scheduling. When a delivery fails, the worker persists the new state, computes the next attempt time, and the dispatcher re-enqueues the task for that time. Asynq is used as transport and execution, not as a policy engine. Queue-level retries are reserved for infrastructure failures, such as a worker crashing mid-task, where the task itself needs to be re-run.",
      },
      { type: "h3", text: "Jitter is not optional" },
      {
        type: "p",
        text: "Without jitter, every delivery that fails at the same moment retries at the same moment. A brief endpoint outage becomes a synchronized retry storm the instant the endpoint recovers. Bounded random jitter spreads those retries across a window, so a recovering endpoint sees a ramp instead of a spike.",
      },
      { type: "h2", text: "Dead letters and replay" },
      {
        type: "p",
        text: "When the attempt budget is exhausted, the delivery moves to failed status. Nothing is deleted. The full attempt history remains, and a single POST to the replay endpoint re-queues the delivery with a fresh budget, preserving the original event payload and attempt history.",
      },
      {
        type: "code",
        lang: "text",
        text: "POST /v1/deliveries/{id}/replay\n\n-> delivery status: pending\n-> attempts: reset for the new run\n-> original attempt history: preserved\n-> new attempts: clearly distinguished as replay, not retry",
      },
      {
        type: "p",
        text: "Replay is also guarded against concurrent duplicate scheduling. Two replay requests arriving at once cannot both enqueue work. The database state transition is the lock.",
      },
      { type: "h2", text: "The principle" },
      {
        type: "quote",
        text: "Retry policy decisions must follow the product specification and be persisted. Do not rely exclusively on in-memory retry timers.",
      },
      {
        type: "p",
        text: "Persisted schedules, persisted attempt history, and a clear separation between queue transport and delivery policy. That is what makes a retry system recoverable instead of merely optimistic.",
      },
    ],
  },
  {
    slug: "ssrf-validation",
    tag: "Security",
    date: "Nov 2026",
    title: "Validating destination URLs against SSRF",
    excerpt:
      "Scheme checks, DNS resolution, connection targets, redirects off — what it takes to safely fetch a URL a user gave you.",
    readingTime: "6 min read",
    blocks: [
      {
        type: "p",
        text: "Webhook delivery is an SSRF vulnerability waiting to happen. The user hands you a URL and you make an HTTP request to it. If you are not careful, that request can reach your own internal services, cloud metadata endpoints, or anything else reachable from your network. Cove treats every destination URL as untrusted input.",
      },
      { type: "h2", text: "The allowlist, not the denylist" },
      {
        type: "p",
        text: "The first check is the scheme. Only HTTP and HTTPS are permitted. Everything else is rejected before any network activity. This alone removes file, ftp, gopher, and the various protocol tricks that turn a URL fetch into something worse.",
      },
      { type: "h2", text: "Resolve, then validate every address" },
      {
        type: "p",
        text: "A hostname is not an address. Before connecting, Cove resolves the hostname through DNS and validates every resolved IP address. The checks reject:",
      },
      {
        type: "ul",
        items: [
          "Loopback addresses, including localhost and 127.0.0.0/8.",
          "Private ranges such as 10.0.0.0/8, 172.16.0.0/12, and 192.168.0.0/16.",
          "Link-local addresses, including 169.254.0.0/16.",
          "Cloud metadata addresses, notably 169.254.169.254.",
          "IPv6 equivalents of all of the above.",
        ],
      },
      {
        type: "p",
        text: "Validation happens at resolution time, not just at registration time. A hostname that resolves safely today can resolve to a private address tomorrow. Re-checking on every delivery closes that window.",
      },
      { type: "h2", text: "DNS rebinding" },
      {
        type: "p",
        text: "The subtle attack is DNS rebinding. An attacker registers a hostname that initially resolves to a public IP, passes validation, and then changes the DNS record to point at an internal address before the connection is made. Validating at resolution and then connecting to the original hostname leaves you open, because the second lookup can return a different answer.",
      },
      {
        type: "p",
        text: "Cove prevents this by validating the addresses and then connecting to the validated addresses directly, rather than re-resolving the hostname at connection time. The IP you checked is the IP you talk to. If DNS changes in between, the connection simply fails rather than reaching a different target.",
      },
      { type: "h2", text: "Redirects are off by default" },
      {
        type: "p",
        text: "An HTTP redirect is a second URL you did not ask for. A safe-looking public URL can 302 to an internal address, and a client that follows redirects automatically will go there. Cove disables redirect following entirely. If an endpoint wants to move, it returns the new location and the delivery fails as a non-2xx response, which the retry policy then handles.",
      },
      { type: "h2", text: "Bounded everything" },
      {
        type: "ul",
        items: [
          "Connection timeout, TLS handshake timeout, and total request timeout, all bounded.",
          "Response body capped at a fixed size, so a hostile endpoint cannot stream gigabytes.",
          "Request payload limited to 256 KB.",
          "No internal service credentials forwarded in outgoing requests.",
        ],
      },
      {
        type: "code",
        lang: "go",
        text: "client := &http.Client{\n    Timeout: 30 * time.Second,\n    CheckRedirect: func(req *http.Request, via []*http.Request) error {\n        return http.ErrUseLastResponse\n    },\n}",
      },
      {
        type: "p",
        text: "The CheckRedirect function returns an error that stops redirect following entirely. Combined with a custom dialer that validates the resolved address, this gives connection-time address validation rather than just registration-time validation.",
      },
      { type: "h2", text: "Ownership is part of security" },
      {
        type: "p",
        text: "SSRF is not the only threat. Every resource operation enforces project ownership, so an authenticated user can only manage endpoints and deliveries that belong to their project. API keys are stored as hashes, signing secrets are encrypted at rest and never returned in ordinary endpoint responses, and rate limits apply per project. Security checks that live only in handlers are not enough, so the same invariants are enforced in the service and repository layers where background jobs also run.",
      },
      {
        type: "quote",
        text: "Treat destination URLs and payloads as untrusted input. Validate DNS resolution and connection destinations. Disable redirects by default.",
      },
    ],
  },
];

export function getPost(slug: string): Post | undefined {
  return posts.find((p) => p.slug === slug);
}
