<script lang="ts">
	import '../app.css';
	import { ModeWatcher } from 'mode-watcher';
	import ThemeToggle from '$lib/components/theme-toggle.svelte';
</script>

<ModeWatcher />
<ThemeToggle />

<div class="min-h-screen bg-background">
	<slot />
</div>
