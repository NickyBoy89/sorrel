<script lang="ts">
	import type { Snippet } from "svelte";
	import PageContainer from "$lib/components/layout/page-container.svelte";
	import ModeToggle from "$lib/components/theme/mode-toggle.svelte";

	let { children }: { children?: Snippet } = $props();
</script>

<div class="flex min-h-svh flex-col bg-background text-foreground">
	<div class="flex justify-end p-4">
		<ModeToggle />
	</div>
	<PageContainer class="flex flex-1 items-center justify-center pb-16">
		{@render children?.()}
	</PageContainer>
</div>
