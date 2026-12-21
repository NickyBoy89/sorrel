<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import MenuItemEditor from "./menu-item-editor.svelte";

	const { Story } = defineMeta({
		title: "Menu/MenuItemEditor",
		component: MenuItemEditor,
	});
</script>

<script lang="ts">
	import type { MenuItem } from "$lib/menu.js";

	const item: MenuItem = {
		id: 1,
		name: "Roast chicken",
		description: "Crispy roast chicken served with seasonal vegetables",
		section: "mains",
	};
</script>

<Story name="Default" asChild>
	<MenuItemEditor {item} onchange={() => {}} />
</Story>
