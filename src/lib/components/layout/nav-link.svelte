<script lang="ts">
	import { page } from "$app/state";
	import { isActivePath, type NavItem } from "$lib/navigation.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		item: NavItem;
		variant?: "top" | "bottom";
	};

	let { item, variant = "top" }: Props = $props();

	const active = $derived(isActivePath(page.url.pathname, item.href));
	const Icon = $derived(item.icon);
</script>

{#if variant === "top"}
	<Button
		href={item.href}
		variant={active ? "secondary" : "ghost"}
		size="sm"
		aria-current={active ? "page" : undefined}
	>
		<Icon />
		{item.label}
	</Button>
{:else}
	<a
		href={item.href}
		aria-current={active ? "page" : undefined}
		class={cn(
			"text-muted-foreground flex flex-col items-center gap-0.5 py-2 text-[11px] transition-colors",
			active && "text-foreground",
		)}
	>
		<Icon size={22} weight={active ? "fill" : "regular"} />
		<span>{item.label}</span>
	</a>
{/if}
