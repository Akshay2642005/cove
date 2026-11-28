import http from 'k6/http';
import { check, sleep } from 'k6';
import { env, baseUrl, clerkToken, projectId, apiKey, jsonHeaders, projectHeaders, createProject, createApiKey } from './lib.js';
import { makeSummary } from './summary.js';

export const options = {
  vus: parseInt(env('VUS', '20')),
  duration: env('DURATION', '5m'),
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  thresholds: {
    'http_req_duration': ['p(95)<750', 'p(99)<1500'],
    'http_req_failed': ['rate<0.01'],
  },
};

export function setup() {
  let project = projectId();
  let key = apiKey();
  const token = clerkToken();
  if (!project && token) {
    project = createProject(token);
  }
  if (!key && token && project) {
    key = createApiKey(token, project);
  }
  if (!key) {
    throw new Error('API_KEY is required');
  }
  return { project: project, apiKey: key };
}

export default function (data) {
  const idempotencyKey = 'k6-' + __VU + '-' + __ITER + '-' + Date.now();
  const res = http.post(baseUrl() + '/api/v1/events', JSON.stringify({
    type: 'order.created',
    data: { amount: 1 },
  }), {
    headers: Object.assign({ 'Idempotency-Key': idempotencyKey, 'Authorization': 'Bearer ' + data.apiKey }, jsonHeaders('')),
  });
  check(res, {
    'ingest accepted': (r) => r.status === 202,
  });
  sleep(0.1);
}

export function handleSummary(data) {
  return makeSummary(data, 'ingestion');
}
