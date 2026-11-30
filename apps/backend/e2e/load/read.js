import http from 'k6/http';
import { check, sleep } from 'k6';
import { env, baseUrl, clerkToken, projectId, projectHeaders } from './lib.js';
import { makeSummary } from './summary.js';

export const options = {
  vus: parseInt(env('VUS', '10')),
  duration: env('DURATION', '5m'),
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  thresholds: {
    'http_req_duration': ['p(95)<300', 'p(99)<750'],
    'http_req_failed': ['rate<0.01'],
  },
};

export function setup() {
  const token = clerkToken();
  const project = projectId();
  if (!token || !project) {
    throw new Error('CLERK_TOKEN and PROJECT_ID are required');
  }
  return { token: token, project: project };
}

export default function (data) {
  const headers = projectHeaders(data.token, data.project);
  const deliveries = http.get(baseUrl() + '/api/v1/deliveries?page=1&limit=20', { headers: headers });
  check(deliveries, { 'deliveries ok': (r) => r.status === 200 });
  const events = http.get(baseUrl() + '/api/v1/events?page=1&limit=20', { headers: headers });
  check(events, { 'events ok': (r) => r.status === 200 });
  sleep(0.1);
}

export function handleSummary(data) {
  return makeSummary(data, 'read');
}
