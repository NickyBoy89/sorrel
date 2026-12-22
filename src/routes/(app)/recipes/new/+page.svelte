<script lang="ts">
	import { goto } from "$app/navigation";
	import { APIUrl } from "$lib/constants.js";
	import { Recipes } from "$lib/api/recipe.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import RecipeEditor from "$lib/components/recipe/recipe-editor.svelte";
	import type { RecipeEditorSubmission } from "$lib/recipe.js";
	import { toastSuccess } from "$lib/toast.js";

	const api = new Recipes(APIUrl);

	const createRecipe = async ({ content, pendingImage }: RecipeEditorSubmission) => {
		let created = await api.create(content);
		if (pendingImage) {
			created = await api.uploadImage(created.id, pendingImage);
		}
		toastSuccess("Recipe created");
		await goto(`/recipes/recipe/?id=${created.id}`);
	};
</script>

<PageHeader
	title="New recipe"
	description="Add the details, ingredients, and steps for a new dish."
	backHref="/recipes/"
	backLabel="All recipes"
/>

<RecipeEditor cancelHref="/recipes/" submitLabel="Create recipe" onsubmit={createRecipe} />
