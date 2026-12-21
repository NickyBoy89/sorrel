<script lang="ts">
	import { onMount } from "svelte";
	import ForkKnife from "phosphor-svelte/lib/ForkKnife";
	import Plus from "phosphor-svelte/lib/Plus";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { Recipes } from "$lib/api/recipe.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import RecipeCard from "$lib/components/recipe/recipe-card.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Dialog from "$lib/components/ui/dialog/index.js";
	import { DEFAULT_RECIPE_COLOR, type Recipe } from "$lib/recipe.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let recipes = $state<Array<Recipe>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let createOpen = $state(false);
	let newName = $state("");
	let creating = $state(false);

	const api = new Recipes(APIUrl);

	const load = async () => {
		loading = true;
		error = null;
		try {
			recipes = await api.findAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(load);

	const createRecipe = async (event: SubmitEvent) => {
		event.preventDefault();
		const name = newName.trim();
		if (creating || name.length === 0) return;
		creating = true;
		try {
			await api.create({ name, color: DEFAULT_RECIPE_COLOR, ingredient_ids: [] });
			createOpen = false;
			newName = "";
			toastSuccess("Recipe created");
			await load();
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			creating = false;
		}
	};
</script>

<PageHeader title="Recipes" description="Save dishes and keep their ingredients handy.">
	{#snippet actions()}
		<Button size="sm" onclick={() => (createOpen = true)}>
			<Plus />
			New recipe
		</Button>
	{/snippet}
</PageHeader>

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load recipes" />
		<Button variant="outline" onclick={load}>Try again</Button>
	</div>
{:else if recipes.length === 0}
	<EmptyState
		title="No recipes yet"
		description="Create your first recipe to get started."
		icon={ForkKnife}
	>
		{#snippet action()}
			<Button onclick={() => (createOpen = true)}>
				<Plus />
				New recipe
			</Button>
		{/snippet}
	</EmptyState>
{:else}
	<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
		{#each recipes as recipe (recipe.id)}
			<RecipeCard {recipe} />
		{/each}
	</div>
{/if}

<Dialog.Root bind:open={createOpen}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>New recipe</Dialog.Title>
			<Dialog.Description>Give the recipe a name to get started.</Dialog.Description>
		</Dialog.Header>
		<form class="space-y-4" onsubmit={createRecipe}>
			<LabeledInput
				id="new-recipe-name"
				label="Name"
				placeholder="e.g. Roast chicken"
				bind:value={newName}
				disabled={creating}
			/>
			<Dialog.Footer>
				<Button
					type="button"
					variant="outline"
					disabled={creating}
					onclick={() => (createOpen = false)}
				>
					Cancel
				</Button>
				<Button type="submit" disabled={creating || newName.trim().length === 0}>
					{#if creating}
						<Spinner class="animate-spin" />
					{/if}
					Create
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
