<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Label } from '$lib/components/ui/label';
	import { Alert, AlertDescription } from '$lib/components/ui/alert';
	import { Trash2, Plus, Loader2 } from '@lucide/svelte';

	interface Todo {
		id: number;
		text: string;
		completed: boolean;
		created_at: string;
	}

	let todos: Todo[] = $state([]);
	let newTodo = $state('');
	let loading = $state(false);
	let error = $state('');

	async function fetchTodos() {
		try {
			loading = true;
			error = '';
			const response = await fetch('/api/todos');
			if (!response.ok) throw new Error('Failed to fetch todos');
			todos = await response.json();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to load todos';
			console.error('Error fetching todos:', err);
		} finally {
			loading = false;
		}
	}

	async function createTodo() {
		if (!newTodo.trim()) return;

		try {
			loading = true;
			error = '';
			const response = await fetch('/api/todos', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ text: newTodo.trim() })
			});

			if (!response.ok) throw new Error('Failed to create todo');
			const todo: Todo = await response.json();
			todos = [...todos, todo];
			newTodo = '';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to create todo';
			console.error('Error creating todo:', err);
		} finally {
			loading = false;
		}
	}

	async function toggleTodo(todo: Todo) {
		const previousCompleted = todo.completed;
		// Optimistically update the UI
		todo.completed = !todo.completed;

		try {
			error = '';
			const response = await fetch(`/api/todos/${todo.id}`, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ completed: todo.completed })
			});

			if (!response.ok) throw new Error('Failed to update todo');
			const updated: Todo = await response.json();
			todos = todos.map((t) => (t.id === updated.id ? updated : t));
		} catch (err) {
			// Revert on error
			todo.completed = previousCompleted;
			error = err instanceof Error ? err.message : 'Failed to update todo';
			console.error('Error updating todo:', err);
		}
	}

	async function deleteTodo(id: number) {
		try {
			error = '';
			const response = await fetch(`/api/todos/${id}`, {
				method: 'DELETE'
			});

			if (!response.ok) throw new Error('Failed to delete todo');
			todos = todos.filter((t) => t.id !== id);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to delete todo';
			console.error('Error deleting todo:', err);
		}
	}

	function handleKeyPress(event: KeyboardEvent) {
		if (event.key === 'Enter') {
			createTodo();
		}
	}

	fetchTodos();
</script>

<div class="container mx-auto max-w-2xl p-4 md:p-6 lg:p-8">
	<Card class="w-full">
		<CardHeader>
			<CardTitle class="text-3xl font-bold text-center">Todo List</CardTitle>
			<CardDescription class="text-center">
				A modern todo app built with SvelteKit, shadcn-svelte, and Go
			</CardDescription>
		</CardHeader>
		<CardContent class="space-y-6">
			{#if error}
				<Alert variant="destructive">
					<AlertDescription>{error}</AlertDescription>
				</Alert>
			{/if}

			<div class="flex gap-2">
				<Input
					bind:value={newTodo}
					onkeypress={handleKeyPress}
					placeholder="Add a new todo..."
					disabled={loading}
					class="flex-1"
				/>
				<Button onclick={createTodo} disabled={loading || !newTodo.trim()} size="default">
					{#if loading}
						<Loader2 class="size-4 animate-spin" />
					{:else}
						<Plus class="size-4" />
					{/if}
					Add
				</Button>
			</div>

			{#if loading && todos.length === 0}
				<div class="flex items-center justify-center py-12">
					<Loader2 class="size-6 animate-spin text-muted-foreground" />
					<span class="ml-2 text-muted-foreground">Loading todos...</span>
				</div>
			{/if}

			{#if todos.length === 0 && !loading}
				<div class="text-center py-12 text-muted-foreground">
					<p class="text-lg">No todos yet. Add one above!</p>
				</div>
			{/if}

			{#if todos.length > 0}
				<div class="space-y-2">
					{#each todos as todo (todo.id)}
						<div
							class="flex items-center gap-3 rounded-lg border p-4 transition-colors hover:bg-accent/50 {todo.completed
								? 'opacity-60'
								: ''}"
						>
							<Checkbox
								bind:checked={todo.completed}
								onchange={() => toggleTodo(todo)}
								disabled={loading}
							/>
							<Label
								class="flex-1 cursor-pointer {todo.completed
									? 'text-muted-foreground line-through'
									: ''}"
								onclick={() => {
									todo.completed = !todo.completed;
									toggleTodo(todo);
								}}
							>
								{todo.text}
							</Label>
							<Button
								variant="ghost"
								size="icon"
								onclick={() => deleteTodo(todo.id)}
								disabled={loading}
								aria-label="Delete todo"
							>
								<Trash2 class="size-4 text-destructive" />
							</Button>
						</div>
					{/each}
				</div>

				<div class="flex items-center justify-center gap-4 pt-4 border-t text-sm text-muted-foreground">
					<span>Total: <strong class="text-foreground">{todos.length}</strong></span>
					<span>
						Completed: <strong class="text-foreground">{todos.filter((t) => t.completed).length}</strong>
					</span>
					<span>
						Pending: <strong class="text-foreground">{todos.filter((t) => !t.completed).length}</strong>
					</span>
				</div>
			{/if}
		</CardContent>
	</Card>
</div>
