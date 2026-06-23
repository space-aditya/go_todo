import { useTodos } from '../hooks/useTodos';
import TodoForm from './TodoForm';
import TodoItem from './TodoItem';

export default function TodoList() {
  const { todos, loading, error, addTodo, toggleTodo, deleteTodo } = useTodos();

  if (loading) return <p className="text-center py-4">Loading...</p>;
  if (error) return <p className="text-red-500 text-center py-4">Error: {error}</p>;

  return (
    <div className="max-w-xl mx-auto p-4">
      <h1 className="text-2xl font-bold mb-4">Todo List</h1>
      <TodoForm onAdd={addTodo} />
      {todos.length === 0 ? (
        <p className="text-gray-500 text-center py-8">No todos yet. Add one above.</p>
      ) : (
        <ul className="divide-y">
          {todos.map(todo => (
            <TodoItem
              key={todo.id}
              todo={todo}
              onToggle={toggleTodo}
              onDelete={deleteTodo}
            />
          ))}
        </ul>
      )}
    </div>
  );
}