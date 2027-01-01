import { apiUrl } from './origin'
import type { Problem } from './types'

const BASE = apiUrl('/api/v1')

// ApiError carries the RFC 9457 problem the server sent. status is 0 when
// the request never reached the server (offline, DNS, server down).
export class ApiError extends Error {
  readonly status: number
  readonly problem: Problem | null

  constructor(status: number, problem: Problem | null) {
    super(problem?.title ?? (status === 0 ? 'Network error' : `HTTP ${status}`))
    this.name = 'ApiError'
    this.status = status
    this.problem = problem
  }
}

// token: the access token, for a route that needs the user signed in. Only
// those routes send it: a request with Authorization makes the browser ask
// the API first (a CORS preflight), which the public routes need not pay for
export function apiGet<T>(path: string, signal?: AbortSignal, token?: string): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (token) headers.Authorization = `Bearer ${token}`
  return request<T>(path, { signal, headers })
}

// POST with a JSON body, for questions too big for a URL ("what if…")
export function apiPost<T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> {
  return request<T>(path, {
    method: 'POST',
    signal,
    headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
}

// PUT or DELETE for what the signed-in user keeps; the answer is 204. Mostly
// the URL says it all and there is no body
export function apiSend(
  method: 'PUT' | 'DELETE',
  path: string,
  token: string,
  body?: unknown,
): Promise<void> {
  const headers: Record<string, string> = {
    Accept: 'application/json',
    Authorization: `Bearer ${token}`,
  }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  return request<void>(path, { method, headers, body: JSON.stringify(body) })
}

async function request<T>(path: string, init: RequestInit): Promise<T> {
  const { signal } = init
  let res: Response
  try {
    res = await fetch(BASE + path, init)
  } catch (err) {
    if (signal?.aborted) throw err // cancelled on purpose, not a network failure
    throw new ApiError(0, null)
  }

  if (!res.ok) {
    throw new ApiError(res.status, await readProblem(res))
  }
  if (res.status === 204) return undefined as T // done, and nothing to tell
  return (await res.json()) as T
}

async function readProblem(res: Response): Promise<Problem | null> {
  if (!res.headers.get('Content-Type')?.includes('application/problem+json')) {
    return null
  }
  try {
    return (await res.json()) as Problem
  } catch {
    return null
  }
}
