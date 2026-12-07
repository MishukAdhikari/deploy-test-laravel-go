import { Head, router, useForm } from '@inertiajs/react';

type Todo = { id: number; title: string; completed: boolean; processed: boolean };

export default function Todos({ todos }: { todos: Todo[] }) {
    const form = useForm({ title: '' });

    return (
        <main className="mx-auto max-w-2xl px-6 py-16 text-slate-900">
            <Head title="Todos" />
            <h1 className="mb-8 text-4xl font-semibold">Todos</h1>
            <form onSubmit={(event) => {
                event.preventDefault();
                form.post('/todos', { onSuccess: () => form.reset() });
            }}>
                <label htmlFor="title" className="mb-2 block font-medium">New todo</label>
                <div className="flex gap-2">
                    <input id="title" required maxLength={255} value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                        className="min-w-0 flex-1 rounded border border-slate-400 px-3 py-2" />
                    <button disabled={form.processing} className="rounded bg-slate-900 px-4 text-white">Add todo</button>
                </div>
                {form.errors.title && <p role="alert" className="text-red-700">{form.errors.title}</p>}
            </form>
            <section className="mt-10">
                <div className="mb-3 flex items-center justify-between">
                    <h2 className="text-xl font-semibold">Todo list</h2>
                    <button className="underline" onClick={() => router.reload({ only: ['todos'] })}>Refresh status</button>
                </div>
                {todos.length === 0 && <p>No todos yet.</p>}
                <ul className="divide-y divide-slate-200">
                    {todos.map((todo) => (
                        <li key={todo.id} className="flex items-center gap-4 py-4">
                            <label className="flex min-w-0 flex-1 items-center gap-3">
                                <input type="checkbox" checked={todo.completed}
                                    onChange={() => router.patch(`/todos/${todo.id}`, {}, { preserveScroll: true })} />
                                <span className={todo.completed ? 'break-words line-through' : 'break-words'}>{todo.title}</span>
                            </label>
                            <small>{todo.processed ? 'Processed' : 'Queued'}</small>
                            <button aria-label={`Delete ${todo.title}`} className="text-red-700 underline"
                                onClick={() => router.delete(`/todos/${todo.id}`, { preserveScroll: true })}>Delete</button>
                        </li>
                    ))}
                </ul>
            </section>
        </main>
    );
}
