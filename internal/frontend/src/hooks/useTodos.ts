import { useState, useEffect, useCallback } from 'react';
import { api, type TodoResponse } from '../api/todos';

export function useTodos() {
  const [todos, setTodos] = useState<TodoResponse[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchTodos = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.list(false);
      setTodos(data);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load todos');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { fetchTodos(); }, [fetchTodos]);

  const addTodo = async (task: string, dueDate: string) => {
    const newTodo = await api.create({ task, due_date: dueDate });
    setTodos(prev => [...prev, newTodo]);
    return newTodo;
  };

  const toggleTodo = async (id: number, completed: boolean) => {
    const updated = await api.update(id, { completed: !completed });
    setTodos(prev => prev.map(t => (t.id === id ? updated : t)));
  };

  const deleteTodo = async (id: number) => {
    await api.delete(id);
    setTodos(prev => prev.filter(t => t.id !== id));
  };

  return { todos, loading, error, addTodo, toggleTodo, deleteTodo };
}