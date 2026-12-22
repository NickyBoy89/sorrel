<script lang="ts">
	import Clock from "phosphor-svelte/lib/Clock";
	import ForkKnife from "phosphor-svelte/lib/ForkKnife";
	import * as Card from "$lib/components/ui/card/index.js";
	import { recipeColor, recipeImageSrc, type Recipe, type RecipeSummary } from "$lib/recipe.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		recipe: Recipe | RecipeSummary;
		class?: string;
	};

	let { recipe, class: className }: Props = $props();

	let imageFailed = $state(false);
	const imageSrc = $derived(recipeImageSrc(recipe));
	const placeholderColor = $derived(recipeColor(recipe.name, recipe.description));
	const ingredientCount = $derived(
		"ingredient_count" in recipe ? recipe.ingredient_count : recipe.ingredients.length,
	);
</script>

<a
	href={`/recipes/recipe/?id=${recipe.id}`}
	class={cn("group block focus-visible:outline-none", className)}
	aria-label={`Open ${recipe.name}`}
>
	<Card.Root
		class="h-full overflow-hidden py-0 transition-shadow group-hover:shadow-md group-focus-visible:ring-2"
	>
		<div class="bg-muted relative aspect-[4/3] w-full overflow-hidden">
			{#if imageSrc && !imageFailed}
				<img
					src={imageSrc}
					alt=""
					class="h-full w-full object-cover motion-safe:transition-transform motion-safe:duration-300 motion-safe:group-hover:scale-[1.03] motion-reduce:transition-none"
					loading="lazy"
					onerror={() => (imageFailed = true)}
				/>
			{:else}
				<div
					class="flex h-full w-full items-center justify-center"
					style={`background-color: ${placeholderColor}`}
				>
					<ForkKnife class="size-10 text-white/85" aria-hidden="true" />
				</div>
			{/if}
		</div>
		<Card.Content class="space-y-1.5 p-3">
			<Card.Title class="truncate text-sm font-semibold">{recipe.name}</Card.Title>
			{#if recipe.description}
				<Card.Description class="line-clamp-2 min-h-8 text-xs">
					{recipe.description}
				</Card.Description>
			{/if}
			<div class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
				<span class="tabular-nums">
					{ingredientCount}
					{ingredientCount === 1 ? "ingredient" : "ingredients"}
				</span>
				{#if recipe.active_time}
					<span class="inline-flex items-center gap-1 tabular-nums">
						<Clock class="size-3.5" aria-hidden="true" />
						{recipe.active_time}
					</span>
				{/if}
			</div>
		</Card.Content>
	</Card.Root>
</a>
