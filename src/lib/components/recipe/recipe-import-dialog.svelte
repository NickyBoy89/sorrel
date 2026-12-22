<script lang="ts">
	import FileArrowUp from "phosphor-svelte/lib/FileArrowUp";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { RecipeImportPayload } from "$lib/recipe.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Dialog from "$lib/components/ui/dialog/index.js";
	import { Input } from "$lib/components/ui/input/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import { errorMessage } from "$lib/tools.js";

	type Props = {
		open?: boolean;
		onimport: (payload: RecipeImportPayload) => Promise<void>;
	};

	let { open = $bindable(false), onimport }: Props = $props();

	let parsed = $state<RecipeImportPayload | null>(null);
	let fileName = $state("");
	let importError = $state<string | null>(null);
	let importing = $state(false);

	const recipeList = $derived(
		parsed === null ? [] : Array.isArray(parsed) ? parsed : [parsed],
	);
	const recipeCount = $derived(recipeList.length);

	$effect(() => {
		if (!open) {
			parsed = null;
			fileName = "";
			importError = null;
		}
	});

	const handleFileChange = async (event: Event) => {
		if (!(event.currentTarget instanceof HTMLInputElement)) return;
		const input = event.currentTarget;
		const file = input.files?.[0];
		if (!file) return;

		fileName = file.name;
		importError = null;
		parsed = null;

		try {
			const text = await file.text();
			let data: unknown;
			try {
				data = JSON.parse(text);
			} catch {
				importError = "That file is not valid JSON.";
				return;
			}
			const result = RecipeImportPayload.safeParse(data);
			if (!result.success) {
				importError = "That JSON does not match the recipe format.";
				return;
			}
			parsed = result.data;
		} catch (error) {
			importError = errorMessage(error);
		} finally {
			input.value = "";
		}
	};

	const handleImport = async () => {
		if (!parsed || importing) return;
		importing = true;
		importError = null;
		try {
			await onimport(parsed);
			open = false;
		} catch (error) {
			importError = errorMessage(error);
		} finally {
			importing = false;
		}
	};
</script>

<Dialog.Root bind:open>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Import recipes</Dialog.Title>
			<Dialog.Description>
				Choose a JSON file containing one recipe object or an array of recipes. Imports
				always create new recipes.
			</Dialog.Description>
		</Dialog.Header>

		<div class="space-y-4">
			<div class="flex flex-col gap-1.5">
				<Label for="recipe-import-file">Recipe JSON file</Label>
				<Input
					id="recipe-import-file"
					type="file"
					accept=".json,application/json"
					onchange={handleFileChange}
					disabled={importing}
				/>
			</div>

			{#if importError}
				<p class="text-destructive text-xs" role="alert">{importError}</p>
			{/if}

			{#if parsed}
				<div class="bg-muted/50 space-y-1 border p-3 text-xs">
					<p class="font-medium">
						{recipeCount}
						{recipeCount === 1 ? "recipe" : "recipes"} ready to import
						{#if fileName}
							from {fileName}
						{/if}
					</p>
					<ul class="text-muted-foreground list-disc pl-4">
						{#each recipeList as recipe, index (index)}
							<li class="truncate">{recipe.name}</li>
						{/each}
					</ul>
				</div>
			{/if}
		</div>

		<Dialog.Footer>
			<Button
				type="button"
				variant="outline"
				disabled={importing}
				onclick={() => (open = false)}
			>
				Cancel
			</Button>
			<Button type="button" disabled={importing || !parsed} onclick={handleImport}>
				{#if importing}
					<Spinner class="animate-spin" />
				{:else}
					<FileArrowUp />
				{/if}
				Import
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
