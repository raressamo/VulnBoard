const NETWORK_MESSAGE = 'Serverul nu răspunde. Verifică conexiunea și încearcă din nou.';
const RESPONSE_MESSAGE = 'Serverul a trimis un răspuns neașteptat. Încearcă din nou.';

const TIMEOUT_MS = 15000;

let csrfToken = null;

export class ApiError extends Error {
  constructor(status, { code = '', message = RESPONSE_MESSAGE, fields = {} } = {}) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

function buildRequest(method, body) {
  if(body === undefined || body instanceof FormData) return { method, body, headers: {} };
  return { method, body: JSON.stringify(body), headers: { 'Content-Type': 'application/json' } };
}

async function send(path, request) {
  try {
    const response = await fetch(`/api${path}`, { ...request, signal: AbortSignal.timeout(TIMEOUT_MS) });
    return { response, text: await response.text() };
  } catch {
    throw new ApiError(0, { code: 'NETWORK_ERROR', message: NETWORK_MESSAGE });
  }
}

function parse(text, status) {
  if(text === '') return null;
  try {
    return JSON.parse(text);
  } catch {
    throw new ApiError(status);
  }
}

async function loadCsrfToken() {
  const { data } = await apiFetch('/csrf');
  return data.token;
}

export async function apiFetch(path, { method = 'GET', body } = {}) {
  const request = buildRequest(method, body);
  if(method !== 'GET') {
    csrfToken ??= await loadCsrfToken();
    request.headers['X-CSRF-Token'] = csrfToken;
  }

  const { response, text } = await send(path, request);
  if(response.status === 403) csrfToken = null;
  const payload = parse(text, response.status);
  if(!response.ok) throw new ApiError(response.status, payload?.error);
  return payload;
}
