<script lang="ts">
	import { onMount } from "svelte";
	import Plus from "phosphor-svelte/lib/Plus";
	import ShoppingCart from "phosphor-svelte/lib/ShoppingCart";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { GroceryListApi } from "$lib/api/groceryList.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import GroceryListCard from "$lib/components/grocery/grocery-list-card.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { GroceryList } from "$lib/grocery_list.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let lists = $state<Array<GroceryList>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let creating = $state(false);

	const groceryListApi = new GroceryListApi(APIUrl);

	const load = async () => {
		loading = true;
		error = null;
		try {
			lists = await groceryListApi.findAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(load);

	const createList = async () => {
		if (creating) return;
		creating = true;
		try {
			await groceryListApi.create();
			await load();
			toastSuccess("Grocery list created");
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			creating = false;
		}
	};
</script>

<PageHeader title="Grocery lists" description="Plan what you need and share lists with others.">
	{#snippet actions()}
		<Button onclick={createList} disabled={creating}>
			{#if creating}
				<Spinner class="animate-spin" />
			{:else}
				<Plus />
			{/if}
			New list
		</Button>
	{/snippet}
</PageHeader>

{#if loading}
	<LoadingState rows={3} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load grocery lists" />
		<Button variant="outline" onclick={load}>Try again</Button>
	</div>
{:else if lists.length === 0}
	<EmptyState
		title="No grocery lists yet"
		description="Create a grocery list to start adding items."
		icon={ShoppingCart}
	>
		{#snippet action()}
			<Button onclick={createList} disabled={creating}>
				<Plus />
				New list
			</Button>
		{/snippet}
	</EmptyState>
{:else}
	<div class="space-y-3">
		{#each lists as list (list.id)}
			<GroceryListCard {list} onchange={load} />
		{/each}
	</div>
{/if}
