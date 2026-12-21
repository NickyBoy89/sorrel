<script lang="ts">
	import type { Snippet } from "svelte";
	import { page } from "$app/state";
	import { Button } from "$lib/components/ui/button/index.js";
	import { isActivePath } from "$lib/navigation.js";

	let { children }: { children?: Snippet } = $props();

	const links = [
		{ href: "/admin/", label: "Menus" },
		{ href: "/admin/users/", label: "Users" },
	] as const;

	const isActive = (href: string): boolean => {
		if (href === "/admin/") {
			return page.url.pathname === "/admin/" || page.url.pathname === "/admin";
		}
		return isActivePath(page.url.pathname, href);
	};
</script>

<nav class="mb-4 flex items-center gap-1 border-b pb-2" aria-label="Admin">
	{#each links as link (link.href)}
		<Button
			href={link.href}
			variant={isActive(link.href) ? "secondary" : "ghost"}
			size="sm"
			aria-current={isActive(link.href) ? "page" : undefined}
		>
			{link.label}
		</Button>
	{/each}
</nav>

{@render children?.()}
