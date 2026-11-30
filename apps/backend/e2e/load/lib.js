import http from 'k6/http';

export function env(name, fallback) {
  const value = __ENV[name];
  return value === undefined || value === '' ? fallback : value;
}

export function baseUrl() {
  return env('BASE_URL', 'http://localhost:8080');
}

export function clerkToken() {
  return env('CLERK_TOKEN', '');
}

export function projectId() {
  return env('PROJECT_ID', '');
}

export function apiKey() {
  return env('API_KEY', '');
}

export function receiverUrl() {
  return env('RECEIVER_URL', '');
}

export function jsonHeaders(token) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) {
    headers['Authorization'] = 'Bearer ' + token;
  }
  return headers;
}

export function projectHeaders(token, project) {
  const headers = jsonHeaders(token);
  if (project) {
    headers['X-Cove-Project'] = project;
  }
  return headers;
}

export function createProject(token) {
  const res = http.post(baseUrl() + '/api/v1/projects', JSON.stringify({ name: 'k6-project-' + Date.now() }), {
    headers: jsonHeaders(token),
  });
  if (res.status !== 201 && res.status !== 200) {
    throw new Error('create project failed: ' + res.status + ' ' + res.body);
  }
  return JSON.parse(res.body).id;
}

export function createEndpoint(token, project, url) {
  const res = http.post(baseUrl() + '/api/v1/endpoints', JSON.stringify({ url: url }), {
    headers: projectHeaders(token, project),
  });
  if (res.status !== 201 && res.status !== 200) {
    throw new Error('create endpoint failed: ' + res.status + ' ' + res.body);
  }
  return JSON.parse(res.body).id;
}

export function createSubscription(token, project, endpointId, eventType) {
  const res = http.put(baseUrl() + '/api/v1/endpoints/' + endpointId + '/subscriptions', JSON.stringify({ event_types: [eventType] }), {
    headers: projectHeaders(token, project),
  });
  if (res.status !== 200 && res.status !== 201) {
    // Fall back to the documented replace route shape if the server expects POST.
    const retry = http.post(baseUrl() + '/api/v1/endpoints/' + endpointId + '/subscriptions', JSON.stringify({ event_types: [eventType] }), {
      headers: projectHeaders(token, project),
    });
    if (retry.status !== 200 && retry.status !== 201) {
      throw new Error('create subscription failed: ' + retry.status + ' ' + retry.body);
    }
  }
}

export function createApiKey(token, project) {
  const res = http.post(baseUrl() + '/api/v1/api-keys', JSON.stringify({ name: 'k6-key' }), {
    headers: projectHeaders(token, project),
  });
  if (res.status !== 201 && res.status !== 200) {
    throw new Error('create api key failed: ' + res.status + ' ' + res.body);
  }
  const body = JSON.parse(res.body);
  return body.key;
}
