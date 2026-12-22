<script lang="ts">
	import type { Snippet } from "svelte";
	import { navItems } from "$lib/navigation.js";
	import ModeToggle from "$lib/components/theme/mode-toggle.svelte";
	import BottomNav from "./bottom-nav.svelte";
	import NavLink from "./nav-link.svelte";
	import PageContainer from "./page-container.svelte";

	type Props = {
		children?: Snippet;
	};

	let { children }: Props = $props();
</script>

<div class="min-h-svh bg-background text-foreground">
	<header
		class="sticky top-0 z-40 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/80"
	>
		<PageContainer class="flex h-12 items-center gap-2 py-0">
			<a href="/" class="mr-2 text-sm font-semibold tracking-tight">Sorrel</a>
			<nav class="hidden items-center gap-1 md:flex" aria-label="Main">
				{#each navItems as item (item.href)}
					<NavLink {item} variant="top" />
				{/each}
			</nav>
			<div class="ml-auto flex items-center gap-1">
				<ModeToggle />
			</div>
		</PageContainer>
	</header>

	<PageContainer class="pt-4 pb-24 md:pb-8">
		{@render children?.()}
	</PageContainer>

	<BottomNav />
</div>
