<script lang="ts">
	import * as Card from "$lib/components/ui/card/index.js";
	import type { Recipe } from "$lib/recipe.js";

	type Props = {
		recipe: Recipe;
	};

	let { recipe }: Props = $props();
</script>

<a
	href={`/recipes/recipe/?id=${recipe.id}`}
	class="group block focus-visible:outline-none"
	aria-label={`Open ${recipe.name}`}
>
	<Card.Root class="transition-colors group-hover:bg-accent/50 group-focus-visible:ring-2">
		<Card.Content class="flex items-center gap-3">
			<div
				class="bg-muted size-10 shrink-0 border"
				style={recipe.color ? `background-color: ${recipe.color}` : undefined}
				aria-hidden="true"
			></div>
			<div class="min-w-0 flex-1">
				<Card.Title class="truncate text-sm">{recipe.name}</Card.Title>
				<Card.Description>
					{recipe.ingredients.length}
					{recipe.ingredients.length === 1 ? "ingredient" : "ingredients"}
				</Card.Description>
			</div>
		</Card.Content>
	</Card.Root>
</a>
