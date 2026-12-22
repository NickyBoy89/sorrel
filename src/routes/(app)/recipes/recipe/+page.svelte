<script lang="ts">
	import { goto } from "$app/navigation";
	import { page } from "$app/state";
	import { onMount } from "svelte";
	import Clock from "phosphor-svelte/lib/Clock";
	import DotsThreeVertical from "phosphor-svelte/lib/DotsThreeVertical";
	import DownloadSimple from "phosphor-svelte/lib/DownloadSimple";
	import FilePdf from "phosphor-svelte/lib/FilePdf";
	import ForkKnife from "phosphor-svelte/lib/ForkKnife";
	import PencilSimple from "phosphor-svelte/lib/PencilSimple";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import Trash from "phosphor-svelte/lib/Trash";
	import { APIUrl } from "$lib/constants.js";
	import { Recipes } from "$lib/api/recipe.js";
	import ConfirmDialog from "$lib/components/feedback/confirm-dialog.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import { Button, buttonVariants } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
	import { downloadBlob, downloadText, sanitizeFilename } from "$lib/download.js";
	import { RecipeId, recipeColor, recipeImageSrc, type Recipe } from "$lib/recipe.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let recipeId = $state<RecipeId | null>(null);
	let recipe = $state<Recipe | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let imageFailed = $state(false);
	let deleteOpen = $state(false);
	let busy = $state<"json" | "pdf" | null>(null);

	const api = new Recipes(APIUrl);

	const imageSrc = $derived(recipe ? recipeImageSrc(recipe) : null);
	const placeholderColor = $derived(
		recipe ? recipeColor(recipe.name, recipe.description) : recipeColor("", ""),
	);

	const load = async () => {
		if (recipeId === null) return;
		loading = true;
		error = null;
		imageFailed = false;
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

	const downloadJson = async () => {
		if (!recipe || busy !== null) return;
		busy = "json";
		try {
			const json = await api.exportJson(recipe.id);
			downloadText(json, sanitizeFilename(recipe.name, ".json"));
			toastSuccess("Recipe JSON downloaded");
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			busy = null;
		}
	};

	const downloadPdf = async () => {
		if (!recipe || busy !== null) return;
		busy = "pdf";
		try {
			const pdf = await api.exportPdf(recipe.id);
			downloadBlob(pdf, sanitizeFilename(recipe.name, ".pdf"));
			toastSuccess("Recipe PDF downloaded");
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			busy = null;
		}
	};

	const deleteRecipe = async () => {
		if (!recipe) return;
		await api.delete(recipe.id);
		toastSuccess("Recipe deleted");
		await goto("/recipes/");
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
			<Button variant="outline" size="sm" href={`/recipes/recipe/edit/?id=${recipe.id}`}>
				<PencilSimple />
				Edit
			</Button>
			<DropdownMenu.Root>
				<DropdownMenu.Trigger
					class={buttonVariants({ variant: "ghost", size: "icon-sm" })}
					aria-label="Recipe actions"
				>
					<DotsThreeVertical />
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end" class="min-w-44">
					<DropdownMenu.Item onSelect={downloadJson} disabled={busy !== null}>
						{#if busy === "json"}
							<Spinner class="animate-spin" />
						{:else}
							<DownloadSimple />
						{/if}
						Download JSON
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={downloadPdf} disabled={busy !== null}>
						{#if busy === "pdf"}
							<Spinner class="animate-spin" />
						{:else}
							<FilePdf />
						{/if}
						Download PDF
					</DropdownMenu.Item>
					<DropdownMenu.Separator />
					<DropdownMenu.Item onSelect={() => (deleteOpen = true)}>
						<Trash />
						Delete recipe
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{/if}
	{/snippet}
</PageHeader>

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
	<article class="space-y-5">
		{#if imageSrc && !imageFailed}
			<div class="max-h-80 overflow-hidden border">
				<img
					src={imageSrc}
					alt={recipe.name}
					class="aspect-[16/9] h-full w-full object-cover"
					onerror={() => (imageFailed = true)}
				/>
			</div>
		{:else}
			<div
				class="flex aspect-[16/9] max-h-64 w-full items-center justify-center border"
				style={`background-color: ${placeholderColor}`}
			>
				<ForkKnife class="size-14 text-white/85" aria-hidden="true" />
			</div>
		{/if}

		{#if recipe.description}
			<p class="text-muted-foreground text-sm">{recipe.description}</p>
		{/if}

		{#if recipe.active_time || recipe.total_time}
			<div class="flex flex-wrap gap-2 text-xs">
				{#if recipe.active_time}
					<div class="bg-muted inline-flex items-center gap-1.5 border px-2.5 py-1 tabular-nums">
						<Clock class="size-3.5" aria-hidden="true" />
						<span class="text-muted-foreground">Active</span>
						<span class="font-medium">{recipe.active_time}</span>
					</div>
				{/if}
				{#if recipe.total_time}
					<div class="bg-muted inline-flex items-center gap-1.5 border px-2.5 py-1 tabular-nums">
						<Clock class="size-3.5" aria-hidden="true" />
						<span class="text-muted-foreground">Total</span>
						<span class="font-medium">{recipe.total_time}</span>
					</div>
				{/if}
			</div>
		{/if}

		<div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.35fr)]">
			<section class="space-y-2">
				<h2 class="text-sm font-semibold">Ingredients</h2>
				{#if recipe.ingredients.length === 0}
					<Card.Root>
						<Card.Content class="text-muted-foreground p-4 text-xs">
							No ingredients listed.
						</Card.Content>
					</Card.Root>
				{:else}
					<Card.Root class="py-0">
						<ul class="divide-y">
							{#each recipe.ingredients as ingredient, index (index)}
								<li class="px-4 py-3">
									<div class="flex items-start justify-between gap-3">
										<span class="text-sm font-medium">{ingredient.name}</span>
										{#if ingredient.quantity}
											<span class="text-muted-foreground shrink-0 text-right text-xs tabular-nums">
												{ingredient.quantity}
											</span>
										{/if}
									</div>
									{#if ingredient.notes.length > 0}
										<ul class="text-muted-foreground mt-1 list-disc space-y-0.5 pl-4 text-xs">
											{#each ingredient.notes as note, index (index)}
												<li>{note}</li>
											{/each}
										</ul>
									{/if}
								</li>
							{/each}
						</ul>
					</Card.Root>
				{/if}
			</section>

			<section class="space-y-2">
				<h2 class="text-sm font-semibold">Steps</h2>
				{#if recipe.steps.length === 0}
					<Card.Root>
						<Card.Content class="text-muted-foreground p-4 text-xs">
							No steps listed.
						</Card.Content>
					</Card.Root>
				{:else}
					<Card.Root>
						<Card.Content class="space-y-5 p-4">
							{#each recipe.steps as section, index (index)}
								<div class="space-y-2">
									<h3 class="text-sm font-semibold">{section.section}</h3>
									<ol class="list-decimal space-y-2 pl-5 text-sm">
										{#each section.steps as step, stepIndex (stepIndex)}
											<li class="pl-1 leading-relaxed">{step}</li>
										{/each}
									</ol>
								</div>
							{/each}
						</Card.Content>
					</Card.Root>
				{/if}
			</section>
		</div>
	</article>
{/if}

<ConfirmDialog
	bind:open={deleteOpen}
	title="Delete this recipe?"
	description={`“${recipe?.name ?? "This recipe"}” will be permanently removed.`}
	confirmLabel="Delete recipe"
	onconfirm={deleteRecipe}
/>
