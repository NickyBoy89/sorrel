<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import MenuRenderer from "./menu-renderer.svelte";

	const { Story } = defineMeta({
		title: "Menu/MenuRenderer",
		component: MenuRenderer,
	});
</script>

<script lang="ts">
	import type { MenuItem } from "$lib/menu.js";

	const sections = new Map<string, Array<MenuItem>>([
		[
			"Mains",
			[
				{
					id: 1,
					name: "Roast chicken",
					description: "Crispy roast chicken served with seasonal vegetables",
					section: "mains",
				},
				{
					id: 2,
					name: "Priya's dal",
					description: "Creamy spiced Indian lentil soup",
					section: "mains",
				},
			],
		],
		[
			"Desserts",
			[
				{
					id: 3,
					name: "Burnt Basque cheesecake",
					description: "Fluffy cheesecake served in the Basque way",
					section: "desserts",
				},
			],
		],
	]);
</script>

<Story name="Default" asChild>
	<MenuRenderer name="Sunday roast" date={new Date(2026, 4, 3)} {sections} />
</Story>
