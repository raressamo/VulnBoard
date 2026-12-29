const NETWORK_MESSAGE = 'Serverul nu răspunde. Verifică conexiunea și încearcă din nou.';
const RESPONSE_MESSAGE = 'Serverul a trimis un răspuns neașteptat. Încearcă din nou.';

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
  if(body === undefined || body instanceof FormData) return { method, body };
  return { method, body: JSON.stringify(body), headers: { 'Content-Type': 'application/json' } };
}

async function send(path, request) {
  try {
    const response = await fetch(`/api${path}`, request);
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

export async function apiFetch(path, { method = 'GET', body } = {}) {
  const { response, text } = await send(path, buildRequest(method, body));
  const payload = parse(text, response.status);
  if(!response.ok) throw new ApiError(response.status, payload?.error);
  return payload;
}
