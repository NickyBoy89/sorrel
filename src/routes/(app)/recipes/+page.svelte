<script lang="ts">
	import { onMount } from "svelte";
	import ForkKnife from "phosphor-svelte/lib/ForkKnife";
	import Plus from "phosphor-svelte/lib/Plus";
	import UploadSimple from "phosphor-svelte/lib/UploadSimple";
	import DownloadSimple from "phosphor-svelte/lib/DownloadSimple";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { Recipes } from "$lib/api/recipe.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import RecipeCard from "$lib/components/recipe/recipe-card.svelte";
	import RecipeImportDialog from "$lib/components/recipe/recipe-import-dialog.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { RecipeImportPayload, RecipeSummary } from "$lib/recipe.js";
	import { downloadText } from "$lib/download.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let recipes = $state<Array<RecipeSummary>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let importOpen = $state(false);
	let exporting = $state(false);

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

	const handleImport = async (payload: RecipeImportPayload) => {
		const created = await api.import(payload);
		const count = created.length;
		toastSuccess(`Imported ${count} ${count === 1 ? "recipe" : "recipes"}`);
		await load();
	};

	const exportAll = async () => {
		if (exporting) return;
		exporting = true;
		try {
			const json = await api.exportAllJson();
			downloadText(json, "recipes.json");
			toastSuccess("Recipes exported");
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			exporting = false;
		}
	};
</script>

<PageHeader title="Recipes" description="Save dishes, ingredients, and methods you want to cook.">
	{#snippet actions()}
		<Button variant="outline" size="sm" onclick={() => (importOpen = true)}>
			<UploadSimple />
			Import
		</Button>
		<Button size="sm" href="/recipes/new/">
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
		description="Create your first recipe, or import a JSON file exported from Sorrel."
		icon={ForkKnife}
	>
		{#snippet action()}
			<div class="flex flex-wrap justify-center gap-2">
				<Button variant="outline" onclick={() => (importOpen = true)}>
					<UploadSimple />
					Import JSON
				</Button>
				<Button href="/recipes/new/">
					<Plus />
					New recipe
				</Button>
			</div>
		{/snippet}
	</EmptyState>
{:else}
	<div class="space-y-3">
		<div class="flex items-center justify-between gap-2">
			<p class="text-xs text-muted-foreground tabular-nums">
				{recipes.length}
				{recipes.length === 1 ? "recipe" : "recipes"}
			</p>
			<Button variant="ghost" size="sm" onclick={exportAll} disabled={exporting}>
				{#if exporting}
					<Spinner class="animate-spin" />
				{:else}
					<DownloadSimple />
				{/if}
				Export all JSON
			</Button>
		</div>
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
			{#each recipes as recipe (recipe.id)}
				<RecipeCard {recipe} />
			{/each}
		</div>
	</div>
{/if}

<RecipeImportDialog bind:open={importOpen} onimport={handleImport} />
