/** Transport shared by the desktop API's discovery probes and hand-offs. */
import { extensionVersion } from './browser.js';

export class ApiError extends Error {
  /**
   * @param {'offline'|'timeout'|'unauthorized'|'http'|'bad-response'} code
   * @param {string} message
   * @param {number} [status]
   */
  constructor(code, message, status = 0) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

function baseUrl(port) {
  return `http://127.0.0.1:${port}/api/v1`;
}

function headers(token, withBody) {
  const h = { 'X-GoDownload-Client': `extension/${extensionVersion}` };
  if (token) h.Authorization = `Bearer ${token}`;
  if (withBody) h['Content-Type'] = 'application/json';
  return h;
}

export async function request(path, { method = 'GET', body, timeout, port, token, requireJson = false }) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeout);
  try {
    const res = await fetch(`${baseUrl(port)}${path}`, {
      method,
      headers: headers(token, body !== undefined),
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal,
      cache: 'no-store',
      credentials: 'omit',   // never leak browser cookies for 127.0.0.1
      redirect: 'error',     // the app never redirects; refuse to follow anywhere else
    });
    let data = null;
    try {
      data = await res.json();
    } catch {
      // Non-JSON bodies are only acceptable for error statuses.
    }
    if (res.status === 401) throw new ApiError('unauthorized', 'Pairing token missing or invalid', 401);
    if (!res.ok) {
      const msg = (data && (data.error || data.message)) || `HTTP ${res.status}`;
      throw new ApiError('http', String(msg), res.status);
    }
    if (data === null || typeof data !== 'object') {
      // A 2xx without a JSON body still means the app accepted the request;
      // treating it as failure would make us restart the download in the browser
      // and produce a duplicate.
      if (requireJson) throw new ApiError('bad-response', 'Unexpected response from GoDownload', res.status);
      data = {};
    }
    return { status: res.status, data };
  } catch (err) {
    if (err instanceof ApiError) throw err;
    if (err?.name === 'AbortError') throw new ApiError('timeout', 'GoDownload did not respond in time');
    throw new ApiError('offline', 'GoDownload app is not running');
  } finally {
    clearTimeout(timer);
  }
}
