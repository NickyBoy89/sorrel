<script lang="ts">
	import type { Component, Snippet } from "svelte";
	import { cn } from "$lib/utils.js";

	type Props = {
		title: string;
		description?: string;
		icon?: Component;
		action?: Snippet;
		class?: string;
	};

	let { title, description, icon: Icon, action, class: className }: Props = $props();
</script>

<div
	class={cn(
		"flex flex-col items-center justify-center gap-2 border border-dashed px-6 py-10 text-center",
		className,
	)}
>
	{#if Icon}
		<Icon class="size-7 text-muted-foreground" weight="duotone" />
	{/if}
	<h2 class="text-sm font-medium">{title}</h2>
	{#if description}
		<p class="max-w-sm text-xs text-muted-foreground">{description}</p>
	{/if}
	{#if action}
		<div class="mt-2">{@render action()}</div>
	{/if}
</div>
