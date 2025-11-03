<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Sun, Moon } from '@lucide/svelte';
	import { mode, toggleMode } from 'mode-watcher';

	let currentMode = $derived(mode.current);
</script>

<Button
	variant="ghost"
	size="icon"
	onclick={toggleMode}
	aria-label="Toggle theme"
	class="fixed top-4 right-4 z-50"
>
	{#if currentMode === 'dark'}
		<Sun class="size-5" />
	{:else}
		<Moon class="size-5" />
	{/if}
</Button>
