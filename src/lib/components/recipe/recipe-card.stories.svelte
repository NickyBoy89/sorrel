<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import RecipeCard from "./recipe-card.svelte";

	const { Story } = defineMeta({
		title: "Recipe/RecipeCard",
		component: RecipeCard,
	});
</script>

<script lang="ts">
	import { Recipe } from "$lib/recipe.js";

	const recipe = Recipe.parse({
		id: 1,
		name: "Roast chicken",
		color: "#f1e4cd",
		ingredients: [
			{ id: 1, name: "Chicken", quantity: "1 whole", checked: false },
			{ id: 2, name: "Rosemary", quantity: "2 sprigs", checked: false },
		],
	});
</script>

<Story name="Default" asChild>
	<RecipeCard {recipe} />
</Story>
