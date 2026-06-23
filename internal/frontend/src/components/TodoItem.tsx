import { type TodoResponse } from '../api/todos';

interface Props {
  todo: TodoResponse;
  onToggle: (id: number, completed: boolean) => void;
  onDelete: (id: number) => void;
}

export default function TodoItem({ todo, onToggle, onDelete }: Props) {
  return (
    <li style={{
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      gap: '0.5rem',
      width: '100%',
    }}>
      <input
        type="checkbox"
        checked={todo.completed ?? false}
        onChange={() => onToggle(todo.id, todo.completed ?? false)}
      />

      <span data-completed={todo.completed ?? false}>
        {todo.task}
      </span>

      {todo.due_date && (
        <span>
          {todo.due_date}
        </span>
      )}

      <button
        onClick={() => onDelete(todo.id)}
        title="Delete"
      >
        ✕
      </button>
    </li>
  );
}
