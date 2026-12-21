<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import GroceryItemRow from "./grocery-item-row.svelte";

	const { Story } = defineMeta({
		title: "Grocery/GroceryItemRow",
		component: GroceryItemRow,
	});
</script>

<script lang="ts">
	import type { GroceryItem } from "$lib/grocery_list.js";

	const ingredient: GroceryItem = {
		id: 1,
		name: "Flour",
		quantity: "500g",
		checked: false,
	};

	const checkedIngredient: GroceryItem = {
		id: 2,
		name: "Butter",
		quantity: "250g",
		checked: true,
	};
</script>

<Story name="Default" asChild>
	<GroceryItemRow {ingredient} ondelete={() => {}} />
</Story>

<Story name="Checked" asChild>
	<GroceryItemRow ingredient={checkedIngredient} showActions={false} />
</Story>
