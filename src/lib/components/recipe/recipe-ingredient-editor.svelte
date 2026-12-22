<script lang="ts">
	import Plus from "phosphor-svelte/lib/Plus";
	import Trash from "phosphor-svelte/lib/Trash";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import { Textarea } from "$lib/components/ui/textarea/index.js";
	import type { RecipeIngredient } from "$lib/recipe.js";

	type Props = {
		ingredients?: Array<RecipeIngredient>;
		disabled?: boolean;
		idPrefix?: string;
	};

	let {
		ingredients = $bindable([]),
		disabled = false,
		idPrefix = "recipe-ingredient",
	}: Props = $props();

	const addIngredient = () => {
		ingredients = [...ingredients, { name: "", quantity: "", notes: [] }];
	};

	const removeIngredient = (index: number) => {
		ingredients = ingredients.filter((_, itemIndex) => itemIndex !== index);
	};
</script>

<div class="space-y-3">
	{#if ingredients.length === 0}
		<p class="text-muted-foreground text-xs">
			No ingredients yet. Add the first one below.
		</p>
	{/if}

	{#each ingredients as ingredient, index (index)}
		<div class="space-y-3 border p-3">
			<div class="grid gap-2 sm:grid-cols-[minmax(0,1fr)_10rem]">
				<LabeledInput
					id={`${idPrefix}-${index}-name`}
					label="Ingredient"
					placeholder="e.g. Egg"
					bind:value={ingredient.name}
					{disabled}
				/>
				<LabeledInput
					id={`${idPrefix}-${index}-quantity`}
					label="Quantity"
					placeholder="e.g. 2 large"
					bind:value={ingredient.quantity}
					{disabled}
				/>
			</div>

			<div class="flex flex-col gap-1.5">
				<Label for={`${idPrefix}-${index}-notes`} class="text-foreground">Notes</Label>
				<Textarea
					id={`${idPrefix}-${index}-notes`}
					rows={2}
					placeholder="One note per line"
					value={ingredient.notes.join("\n")}
					oninput={(event) => {
						if (event.currentTarget instanceof HTMLTextAreaElement) {
							ingredient.notes = event.currentTarget.value.split("\n");
						}
					}}
					{disabled}
				/>
			</div>

			<div class="flex justify-end">
				<Button
					type="button"
					variant="ghost"
					size="sm"
					onclick={() => removeIngredient(index)}
					{disabled}
				>
					<Trash />
					Remove
				</Button>
			</div>
		</div>
	{/each}

	<Button type="button" variant="outline" size="sm" onclick={addIngredient} {disabled}>
		<Plus />
		Add ingredient
	</Button>
</div>
