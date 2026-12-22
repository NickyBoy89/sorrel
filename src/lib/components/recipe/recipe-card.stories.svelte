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
		name: "Castella",
		description: "Taiwanese-style fluffy soufflé cake",
		active_time: "1 hour",
		total_time: "2 ½ hours",
		image: null,
		ingredients: [
			{ name: "Egg", quantity: "7 large", notes: ["Warmed to room temperature"] },
			{ name: "Milk", quantity: "115g", notes: [] },
			{ name: "Bread flour", quantity: "115g", notes: [] },
		],
		steps: [
			{ section: "Butter + milk", steps: ["Melt the butter.", "Remove from the heat."] },
		],
	});

	const recipeWithImage = Recipe.parse({
		...recipe,
		id: 2,
		name: "Roast chicken",
		description: "Crispy roast chicken served with seasonal vegetables",
		active_time: "20 minutes",
		image:
			"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='800' height='600'%3E%3Crect width='800' height='600' fill='%23c28f5a'/%3E%3Ccircle cx='400' cy='260' r='130' fill='%23f1e4cd'/%3E%3C/svg%3E",
	});
</script>

<Story name="Placeholder" asChild>
	<div class="w-72">
		<RecipeCard recipe={recipe} />
	</div>
</Story>

<Story name="With image" asChild>
	<div class="w-72">
		<RecipeCard recipe={recipeWithImage} />
	</div>
</Story>
