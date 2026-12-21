<script lang="ts">
	import type { Snippet } from "svelte";
	import { cn } from "$lib/utils.js";

	type Props = {
		children?: Snippet;
		class?: string;
	};

	let { children, class: className }: Props = $props();
</script>

<div class={cn("mx-auto w-full max-w-5xl px-4 py-4", className)}>
	{@render children?.()}
</div>
