<script lang="ts">
	import { navItems } from "$lib/navigation.js";
	import NavLink from "./nav-link.svelte";
</script>

<nav
	class="bg-background/95 fixed inset-x-0 bottom-0 z-40 border-t pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden"
	aria-label="Main"
>
	<div class="mx-auto grid max-w-md grid-cols-4">
		{#each navItems as item (item.href)}
			<NavLink {item} variant="bottom" />
		{/each}
	</div>
</nav>
