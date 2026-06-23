import { useState } from 'react';
import type { TodoResponse } from '../api/todos';

interface Props {
  onAdd: (task: string, dueDate: string) => Promise<TodoResponse>;
}

export default function TodoForm({ onAdd }: Props) {
  const [task, setTask] = useState('');
  const [dueDate, setDueDate] = useState('');
  const [adding, setAdding] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!task.trim() || !dueDate) return;
    setAdding(true);
    try {
      await onAdd(task.trim(), dueDate);
      setTask('');
      setDueDate('');
    } finally {
      setAdding(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-3 sm:flex-row mb-6">
      <input
        className="flex-1 border rounded px-3 py-2"
        placeholder="What needs to be done?"
        value={task}
        onChange={e => setTask(e.target.value)}
        required
      />
      <input
        type="date"
        className="border rounded px-3 py-2"
        value={dueDate}
        onChange={e => setDueDate(e.target.value)}
        required
      />
      <button
        type="submit"
        disabled={adding}
        className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 disabled:opacity-50"
      >
        {adding ? 'Adding...' : 'Add'}
      </button>
    </form>
  );
}