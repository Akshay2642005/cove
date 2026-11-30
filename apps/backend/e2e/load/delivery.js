import http from 'k6/http';
import { check, sleep } from 'k6';
import { Trend } from 'k6/metrics';
import { env, baseUrl, clerkToken, projectId, apiKey, jsonHeaders, projectHeaders } from './lib.js';
import { makeSummary } from './summary.js';

const e2eLatency = new Trend('cove_delivery_e2e_ms');

export const options = {
  vus: parseInt(env('VUS', '5')),
  duration: env('DURATION', '2m'),
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  thresholds: {
    'cove_delivery_e2e_ms': ['p(95)<5000', 'p(99)<15000'],
    'http_req_failed': ['rate<0.01'],
  },
};

export function setup() {
  const token = clerkToken();
  const project = projectId();
  const key = apiKey();
  if (!token || !project || !key) {
    throw new Error('CLERK_TOKEN, PROJECT_ID, and API_KEY are required');
  }
  return { token: token, project: project, apiKey: key };
}

export default function (data) {
  const ingestStart = Date.now();
  const ingest = http.post(baseUrl() + '/api/v1/events', JSON.stringify({
    type: 'order.created',
    data: { amount: 1 },
  }), {
    headers: Object.assign({ 'Idempotency-Key': 'k6-delivery-' + __VU + '-' + __ITER + '-' + Date.now(), 'Authorization': 'Bearer ' + data.apiKey }, jsonHeaders('')),
  });
  if (ingest.status !== 202) {
    check(ingest, { 'ingest accepted': (r) => r.status === 202 });
    return;
  }
  const eventId = JSON.parse(ingest.body).id;

  let delivered = false;
  for (let i = 0; i < 50; i++) {
    const list = http.get(baseUrl() + '/api/v1/deliveries?event_id=' + eventId, {
      headers: projectHeaders(data.token, data.project),
    });
    if (list.status === 200 && list.body) {
      let body = null;
      try {
        body = JSON.parse(list.body);
      } catch (error) {
        body = null;
      }
      if (body && body.data && body.data.length > 0 && body.data[0].status === 'delivered') {
        delivered = true;
        break;
      }
      if (body && body.data && body.data.length > 0 && body.data[0].status === 'failed') {
        break;
      }
    }
    sleep(0.2);
  }
  if (delivered) {
    e2eLatency.add(Date.now() - ingestStart);
  }
  check({ delivered: delivered }, { 'delivery completed': (x) => x.delivered === true });
}

export function handleSummary(data) {
  return makeSummary(data, 'delivery');
}
