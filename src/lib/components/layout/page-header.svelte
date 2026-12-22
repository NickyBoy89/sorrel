<script lang="ts">
	import type { Snippet } from "svelte";
	import ArrowLeft from "phosphor-svelte/lib/ArrowLeft";
	import { Button } from "$lib/components/ui/button/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		title: string;
		description?: string;
		backHref?: string;
		backLabel?: string;
		actions?: Snippet;
		class?: string;
	};

	let {
		title,
		description,
		backHref,
		backLabel = "Back",
		actions,
		class: className,
	}: Props = $props();
</script>

<header class={cn("mb-4 flex flex-col gap-2", className)}>
	{#if backHref}
		<Button variant="ghost" size="sm" href={backHref} class="-ml-2 w-fit">
			<ArrowLeft />
			{backLabel}
		</Button>
	{/if}
	<div class="flex flex-wrap items-start justify-between gap-2">
		<div class="min-w-0 space-y-0.5">
			<h1 class="truncate text-lg font-semibold tracking-tight md:text-2xl">
				{title}
			</h1>
			{#if description}
				<p class="text-xs text-muted-foreground md:text-sm">{description}</p>
			{/if}
		</div>
		{#if actions}
			<div class="flex shrink-0 items-center gap-2">
				{@render actions()}
			</div>
		{/if}
	</div>
</header>
