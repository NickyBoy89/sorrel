<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import RecipeEditor from "./recipe-editor.svelte";

	const { Story } = defineMeta({
		title: "Recipe/RecipeEditor",
		component: RecipeEditor,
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
		],
		steps: [
			{
				section: "Butter + milk",
				steps: ["Add milk and butter to a small saucepan.", "Melt the butter."],
			},
		],
	});
</script>

<Story name="New recipe" asChild>
	<RecipeEditor cancelHref="/recipes/" onsubmit={async () => {}} />
</Story>

<Story name="Existing recipe" asChild>
	<RecipeEditor
		{recipe}
		cancelHref="/recipes/"
		submitLabel="Save changes"
		onsubmit={async () => {}}
	/>
</Story>
