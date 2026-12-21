<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import Plus from "phosphor-svelte/lib/Plus";
	import ShoppingCart from "phosphor-svelte/lib/ShoppingCart";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { GroceryListApi } from "$lib/api/groceryList.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import IngredientCombobox from "$lib/components/forms/ingredient-combobox.svelte";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import GroceryItemRow from "$lib/components/grocery/grocery-item-row.svelte";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import type { GroceryItem, Ingredient } from "$lib/grocery_list.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError } from "$lib/toast.js";

	let listId = $state<number | null>(null);
	let items = $state<Array<GroceryItem>>([]);
	let ingredients = $state<Array<Ingredient>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let selectedIngredientId = $state<number | null>(null);
	let quantity = $state("");
	let adding = $state(false);

	const groceryListApi = new GroceryListApi(APIUrl);

	const load = async () => {
		if (listId === null) return;
		error = null;
		try {
			const [itemResult, ingredientResult] = await Promise.all([
				groceryListApi.findItems(listId),
				groceryListApi.findIngredients(),
			]);
			items = itemResult;
			ingredients = ingredientResult;
		} catch (err) {
			error = errorMessage(err);
		}
	};

	const retry = async () => {
		loading = true;
		await load();
		loading = false;
	};

	onMount(async () => {
		const rawId = page.url.searchParams.get("id");
		const parsed = rawId === null ? Number.NaN : Number.parseInt(rawId);
		if (Number.isNaN(parsed)) {
			error = "No grocery list was specified.";
			loading = false;
			return;
		}
		listId = parsed;
		await load();
		loading = false;
	});

	const addItem = async (event: SubmitEvent) => {
		event.preventDefault();
		if (listId === null || selectedIngredientId === null || adding) return;
		const trimmedQuantity = quantity.trim();
		if (trimmedQuantity.length === 0) {
			toastError("Add a quantity before adding the item.");
			return;
		}
		adding = true;
		try {
			await groceryListApi.addItem(listId, selectedIngredientId, trimmedQuantity);
			quantity = "";
			selectedIngredientId = null;
			items = await groceryListApi.findItems(listId);
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			adding = false;
		}
	};

	const handleDeleteItem = (item: GroceryItem) => async () => {
		if (listId === null) return;
		await groceryListApi.deleteItem(listId, item.id);
		items = items.filter((existing) => existing.id !== item.id);
	};

	const createIngredient = async (name: string): Promise<Ingredient | null> => {
		const created = await groceryListApi.createIngredient(name);
		ingredients = [...ingredients, created];
		return created;
	};
</script>

<PageHeader
	title="Groceries"
	description="Add items and quantities as you plan your shop."
	backHref="/grocery_lists/"
	backLabel="All lists"
/>

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load this grocery list" />
		{#if listId !== null}
			<Button variant="outline" onclick={retry}>Try again</Button>
		{/if}
	</div>
{:else}
	<div class="space-y-6">
		<form class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_9rem_auto] sm:items-end" onsubmit={addItem}>
			<div class="flex flex-col gap-1.5">
				<Label for="grocery-ingredient" class="text-foreground">Ingredient</Label>
				<IngredientCombobox
					id="grocery-ingredient"
					ingredients={ingredients}
					bind:value={selectedIngredientId}
					oncreate={createIngredient}
					disabled={adding}
				/>
			</div>
			<LabeledInput
				id="grocery-quantity"
				label="Quantity"
				placeholder="e.g. 2, 500g"
				bind:value={quantity}
				disabled={adding}
			/>
			<Button
				type="submit"
				disabled={adding || selectedIngredientId === null || quantity.trim().length === 0}
			>
				{#if adding}
					<Spinner class="animate-spin" />
				{:else}
					<Plus />
				{/if}
				Add
			</Button>
		</form>

		<section class="space-y-2">
			<div class="flex items-center gap-2">
				<h2 class="text-sm font-semibold">Items on this list</h2>
				{#if items.length > 0}
					<Badge variant="secondary">{items.length}</Badge>
				{/if}
			</div>
			{#if items.length === 0}
				<EmptyState
					title="Nothing on this list yet"
					description="Use the form above to add your first item."
					icon={ShoppingCart}
				/>
			{:else}
				<Card.Root class="py-2">
					<ul class="divide-y">
						{#each items as item (item.id)}
							<li class="px-4">
								<GroceryItemRow ingredient={item} ondelete={handleDeleteItem(item)} />
							</li>
						{/each}
					</ul>
				</Card.Root>
			{/if}
		</section>
	</div>
{/if}
