<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import MenuCard from "./menu-card.svelte";

	const { Story } = defineMeta({
		title: "Menu/MenuCard",
		component: MenuCard,
	});
</script>

<script lang="ts">
	import type { Menu } from "$lib/menu.js";

	const menu: Menu = { id: 1, name: "Sunday roast", date: "2026-05-03T00:00:00Z" };
</script>

<Story name="Default" asChild>
	<MenuCard {menu} />
</Story>

<Story name="Editable" asChild>
	<MenuCard {menu} canEdit onchange={() => {}} />
</Story>
