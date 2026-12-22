<script lang="ts">
	import { untrack } from "svelte";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import LabeledTextarea from "$lib/components/forms/labeled-textarea.svelte";
	import RecipeImagePicker from "$lib/components/recipe/recipe-image-picker.svelte";
	import RecipeIngredientEditor from "$lib/components/recipe/recipe-ingredient-editor.svelte";
	import RecipeStepsEditor from "$lib/components/recipe/recipe-steps-editor.svelte";
	import * as Card from "$lib/components/ui/card/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import {
		recipeImageSrc,
		type Recipe,
		type RecipeContent,
		type RecipeEditorSubmission,
		type RecipeIngredient,
		type RecipeStepSection,
	} from "$lib/recipe.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError } from "$lib/toast.js";

	type Props = {
		recipe?: Recipe;
		cancelHref: string;
		submitLabel?: string;
		onsubmit: (submission: RecipeEditorSubmission) => Promise<void>;
	};

	let { recipe, cancelHref, submitLabel = "Save recipe", onsubmit }: Props = $props();

	const cloneIngredients = (ingredients: Array<RecipeIngredient>): Array<RecipeIngredient> =>
		ingredients.map((ingredient) => ({ ...ingredient, notes: [...ingredient.notes] }));

	const cloneSteps = (steps: Array<RecipeStepSection>): Array<RecipeStepSection> =>
		steps.map((section) => ({ ...section, steps: [...section.steps] }));

	const initialRecipe = untrack(() => recipe);

	let name = $state(initialRecipe?.name ?? "");
	let description = $state(initialRecipe?.description ?? "");
	let activeTime = $state(initialRecipe?.active_time ?? "");
	let totalTime = $state(initialRecipe?.total_time ?? "");
	let ingredients = $state<Array<RecipeIngredient>>(
		initialRecipe
			? cloneIngredients(initialRecipe.ingredients)
			: [{ name: "", quantity: "", notes: [] }],
	);
	let steps = $state<Array<RecipeStepSection>>(
		initialRecipe ? cloneSteps(initialRecipe.steps) : [{ section: "", steps: [""] }],
	);

	let pendingImage = $state<File | null>(null);
	let previewUrl = $state<string | null>(null);
	let imageRemoved = $state(false);
	let saving = $state(false);
	let validationError = $state<string | null>(null);

	const imagePreview = $derived(
		previewUrl ??
			(imageRemoved || !recipe
				? null
				: recipeImageSrc({ id: recipe.id, image: recipe.image })),
	);

	$effect(() => {
		const url = previewUrl;
		return () => {
			if (url) {
				URL.revokeObjectURL(url);
			}
		};
	});

	const handleFile = (file: File) => {
		pendingImage = file;
		imageRemoved = false;
		previewUrl = URL.createObjectURL(file);
	};

	const handleRemoveImage = () => {
		pendingImage = null;
		previewUrl = null;
		imageRemoved = true;
	};

	const handleSubmit = async (event: SubmitEvent) => {
		event.preventDefault();
		if (saving) return;

		validationError = null;
		const trimmedName = name.trim();
		if (!trimmedName) {
			validationError = "Give the recipe a name.";
			return;
		}

		const normalizedIngredients: Array<RecipeIngredient> = [];
		for (const ingredient of ingredients) {
			const ingredientName = ingredient.name.trim();
			const quantity = ingredient.quantity.trim();
			const notes = ingredient.notes.map((note) => note.trim()).filter((note) => note.length > 0);
			if (!ingredientName && !quantity && notes.length === 0) {
				continue;
			}
			if (!ingredientName) {
				validationError = "Each ingredient needs a name.";
				return;
			}
			normalizedIngredients.push({ name: ingredientName, quantity, notes });
		}

		const normalizedSteps: Array<RecipeStepSection> = [];
		for (const section of steps) {
			const sectionTitle = section.section.trim() || "Steps";
			const sectionSteps = section.steps
				.map((step) => step.trim())
				.filter((step) => step.length > 0);
			if (sectionSteps.length === 0) {
				continue;
			}
			normalizedSteps.push({ section: sectionTitle, steps: sectionSteps });
		}

		const content: RecipeContent = {
			name: trimmedName,
			description: description.trim(),
			active_time: activeTime.trim(),
			total_time: totalTime.trim(),
			image: imageRemoved ? null : (recipe?.image ?? null),
			ingredients: normalizedIngredients,
			steps: normalizedSteps,
		};

		saving = true;
		try {
			await onsubmit({ content, pendingImage, imageRemoved });
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			saving = false;
		}
	};
</script>

<form class="space-y-4 pb-24 md:pb-0" onsubmit={handleSubmit} novalidate>
	{#if validationError}
		<ErrorAlert message={validationError} title="Check the recipe" />
	{/if}

	<Card.Root>
		<Card.Content class="space-y-4">
			<h2 class="text-sm font-semibold">Basics</h2>
			<LabeledInput
				id="recipe-name"
				label="Name"
				placeholder="e.g. Castella"
				bind:value={name}
				disabled={saving}
				required
			/>
			<LabeledTextarea
				id="recipe-description"
				label="Description"
				placeholder="What makes this recipe special?"
				rows={3}
				bind:value={description}
				disabled={saving}
			/>
			<div class="grid gap-3 sm:grid-cols-2">
				<LabeledInput
					id="recipe-active-time"
					label="Active time"
					placeholder="e.g. 1 hour"
					bind:value={activeTime}
					disabled={saving}
				/>
				<LabeledInput
					id="recipe-total-time"
					label="Total time"
					placeholder="e.g. 2 ½ hours"
					bind:value={totalTime}
					disabled={saving}
				/>
			</div>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Content class="space-y-4">
			<h2 class="text-sm font-semibold">Image</h2>
			<RecipeImagePicker
				src={imagePreview}
				alt={name.trim() ? `${name.trim()} image` : "Recipe image preview"}
				disabled={saving}
				onfile={handleFile}
				onremove={handleRemoveImage}
			/>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Content class="space-y-4">
			<div class="space-y-1">
				<h2 class="text-sm font-semibold">Ingredients</h2>
				<p class="text-muted-foreground text-xs">
					Names link to your pantry ingredient library automatically.
				</p>
			</div>
			<RecipeIngredientEditor bind:ingredients disabled={saving} />
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Content class="space-y-4">
			<div class="space-y-1">
				<h2 class="text-sm font-semibold">Steps</h2>
				<p class="text-muted-foreground text-xs">
					Group steps into sections. Leave a section title blank to use “Steps”.
				</p>
			</div>
			<RecipeStepsEditor bind:steps disabled={saving} />
		</Card.Content>
	</Card.Root>

	<div
		class="bg-background/95 fixed inset-x-0 bottom-14 z-30 border-t p-3 backdrop-blur md:sticky md:bottom-0 md:mt-4 md:border-t-0 md:bg-transparent md:p-0 md:backdrop-blur-none"
	>
		<div class="mx-auto flex max-w-5xl gap-2">
			<Button type="button" variant="outline" href={cancelHref} class="flex-1 md:flex-none">
				Cancel
			</Button>
			<Button type="submit" disabled={saving} class="flex-1 md:flex-none">
				{#if saving}
					<Spinner class="animate-spin" />
				{/if}
				{submitLabel}
			</Button>
		</div>
	</div>
</form>
