<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import DotsThreeVertical from "phosphor-svelte/lib/DotsThreeVertical";
	import ForkKnife from "phosphor-svelte/lib/ForkKnife";
	import PencilSimple from "phosphor-svelte/lib/PencilSimple";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { Recipes } from "$lib/api/recipe.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import GroceryItemRow from "$lib/components/grocery/grocery-item-row.svelte";
	import { Button, buttonVariants } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import * as Dialog from "$lib/components/ui/dialog/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
	import type { Recipe, RecipeId } from "$lib/recipe.js";
	import { RecipeId as RecipeIdCodec } from "$lib/recipe.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let recipeId = $state<RecipeId | null>(null);
	let recipe = $state<Recipe | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let renameOpen = $state(false);
	let renameValue = $state("");
	let saving = $state(false);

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
		const parsed = rawId === null ? Number.NaN : Number.parseInt(rawId);
		if (Number.isNaN(parsed)) {
			error = "No recipe was specified.";
			loading = false;
			return;
		}
		recipeId = RecipeIdCodec.parse(parsed);
		await load();
	});

	const openRename = () => {
		if (!recipe) return;
		renameValue = recipe.name;
		renameOpen = true;
	};

	const handleRename = async (event: SubmitEvent) => {
		event.preventDefault();
		const name = renameValue.trim();
		if (saving || recipeId === null || name.length === 0) return;
		saving = true;
		try {
			await api.rename(recipeId, name);
			renameOpen = false;
			if (recipe) {
				recipe = { ...recipe, name };
			}
			toastSuccess("Recipe renamed");
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			saving = false;
		}
	};
</script>

<PageHeader
	title={recipe?.name ?? "Recipe"}
	description={recipe
		? `${recipe.ingredients.length} ${recipe.ingredients.length === 1 ? "ingredient" : "ingredients"}`
		: "Recipe details"}
	backHref="/recipes/"
	backLabel="All recipes"
>
	{#snippet actions()}
		{#if recipe}
			<DropdownMenu.Root>
				<DropdownMenu.Trigger
					class={buttonVariants({ variant: "ghost", size: "icon-sm" })}
					aria-label="Recipe actions"
				>
					<DotsThreeVertical />
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end" class="min-w-40">
					<DropdownMenu.Item onSelect={openRename}>
						<PencilSimple />
						Rename recipe
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{/if}
	{/snippet}
</PageHeader>

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load recipe" />
		{#if recipeId !== null}
			<Button variant="outline" onclick={load}>Try again</Button>
		{/if}
	</div>
{:else if recipe}
	<section class="space-y-2">
		<h2 class="text-sm font-semibold">Ingredients</h2>
		{#if recipe.ingredients.length === 0}
			<EmptyState
				title="No ingredients yet"
				description="Ingredients attached to this recipe will show up here."
				icon={ForkKnife}
			/>
		{:else}
			<Card.Root class="py-2">
				<ul class="divide-y">
					{#each recipe.ingredients as ingredient (ingredient.id)}
						<li class="px-4">
							<GroceryItemRow {ingredient} showActions={false} />
						</li>
					{/each}
				</ul>
			</Card.Root>
		{/if}
	</section>
{/if}

<Dialog.Root bind:open={renameOpen}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Rename recipe</Dialog.Title>
			<Dialog.Description>Choose a new name for this recipe.</Dialog.Description>
		</Dialog.Header>
		<form class="space-y-4" onsubmit={handleRename}>
			<LabeledInput
				id="rename-recipe-name"
				label="Name"
				bind:value={renameValue}
				disabled={saving}
			/>
			<Dialog.Footer>
				<Button
					type="button"
					variant="outline"
					disabled={saving}
					onclick={() => (renameOpen = false)}
				>
					Cancel
				</Button>
				<Button type="submit" disabled={saving || renameValue.trim().length === 0}>
					{#if saving}
						<Spinner class="animate-spin" />
					{/if}
					Save
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
