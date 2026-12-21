<script lang="ts">
	import { Skeleton } from "$lib/components/ui/skeleton/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		rows?: number;
		class?: string;
	};

	let { rows = 3, class: className }: Props = $props();
</script>

<div class={cn("space-y-3", className)} aria-busy="true" aria-label="Loading">
	{#each Array.from({ length: rows }) as _, index (index)}
		<Skeleton class="h-14 w-full" />
	{/each}
</div>
