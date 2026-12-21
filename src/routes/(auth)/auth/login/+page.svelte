<script lang="ts">
	import { onMount } from "svelte";
	import { APIUrl } from "$lib/constants.js";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";

	onMount(() => {
		window.location.href = `${APIUrl}/api/auth/login`;
	});
</script>

<div class="w-full max-w-sm space-y-4 text-center">
	<p class="text-sm font-medium">Redirecting to sign in…</p>
	<LoadingState rows={2} />
</div>
