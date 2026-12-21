<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import IngredientCombobox from "./ingredient-combobox.svelte";

	const { Story } = defineMeta({
		title: "Forms/IngredientCombobox",
		component: IngredientCombobox,
	});
</script>

<script lang="ts">
	import type { Ingredient } from "$lib/grocery_list.js";

	const ingredients: Array<Ingredient> = [
		{ id: 1, name: "Flour" },
		{ id: 2, name: "Butter" },
		{ id: 3, name: "Eggs" },
		{ id: 4, name: "Milk" },
	];
</script>

<Story name="Default" asChild>
	<IngredientCombobox
		{ingredients}
		value={null}
		oncreate={async (name) => ({ id: 99, name })}
	/>
</Story>
