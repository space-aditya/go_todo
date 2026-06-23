const API_BASE = import.meta.env.VITE_API_BASE_URL || '';

export interface TodoResponse {
  id: number;
  task: string;
  due_date: string;
  completed?: boolean;
}

export interface CreateRequest {
  task: string;
  due_date: string;
}

export interface UpdateRequest {
  task?: string;
  due_date?: string;
  completed?: boolean;
}

class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${url}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!res.ok) {
    const error = await res.json().catch(() => ({ error: res.statusText }));
    throw new ApiError(error.error || 'Request failed', res.status);
  }
  if (res.status === 204) return undefined as T; // No Content
  return res.json();
}

export const api = {
  list: (includeCompleted = false) =>
    request<TodoResponse[]>(`/todos?include_completed=${includeCompleted}`),

  get: (id: number) =>
    request<TodoResponse>(`/todos/${id}`),

  create: (data: CreateRequest) =>
    request<TodoResponse>('/todos', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: number, data: UpdateRequest) =>
    request<TodoResponse>(`/todos/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  delete: (id: number) =>
    request<void>(`/todos/${id}`, { method: 'DELETE' }),
};