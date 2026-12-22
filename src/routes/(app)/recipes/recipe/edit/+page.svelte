<script lang="ts">
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { onMount } from "svelte";
	import { APIUrl } from "$lib/constants.js";
	import { Recipes } from "$lib/api/recipe.js";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import RecipeEditor from "$lib/components/recipe/recipe-editor.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import { RecipeId, type Recipe, type RecipeEditorSubmission } from "$lib/recipe.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastSuccess } from "$lib/toast.js";

	let recipeId = $state<RecipeId | null>(null);
	let recipe = $state<Recipe | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);

	const api = new Recipes(APIUrl);

	const load = async () => {
		if (recipeId === null) return;
		loading = true;
		error = null;
		try {
			recipe = await api.find(recipeId);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(async () => {
		const rawId = page.url.searchParams.get("id");
		const parsed = RecipeId.safeParse(rawId === null ? Number.NaN : Number(rawId));
		if (!parsed.success) {
			error = "No valid recipe was specified.";
			loading = false;
			return;
		}
		recipeId = parsed.data;
		await load();
	});

	const updateRecipe = async ({ content, pendingImage }: RecipeEditorSubmission) => {
		if (recipeId === null) return;
		let updated = await api.update(recipeId, content);
		if (pendingImage) {
			updated = await api.uploadImage(recipeId, pendingImage);
		}
		toastSuccess("Recipe saved");
		await goto(`/recipes/recipe/?id=${updated.id}`);
	};
</script>

<PageHeader
	title={recipe?.name ?? "Edit recipe"}
	description="Update the recipe details, ingredients, or method."
	backHref={recipeId ? `/recipes/recipe/?id=${recipeId}` : "/recipes/"}
	backLabel={recipe ? "Back to recipe" : "All recipes"}
/>

{#if loading}
	<LoadingState rows={5} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load recipe" />
		{#if recipeId !== null}
			<Button variant="outline" onclick={load}>Try again</Button>
		{/if}
	</div>
{:else if recipe}
	<RecipeEditor
		{recipe}
		cancelHref={`/recipes/recipe/?id=${recipe.id}`}
		submitLabel="Save changes"
		onsubmit={updateRecipe}
	/>
{/if}
