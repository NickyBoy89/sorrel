<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import EmptyState from "./empty-state.svelte";

	const { Story } = defineMeta({
		title: "Feedback/EmptyState",
		component: EmptyState,
	});
</script>

<script lang="ts">
	import Plus from "phosphor-svelte/lib/Plus";
	import ShoppingCart from "phosphor-svelte/lib/ShoppingCart";
	import { Button } from "$lib/components/ui/button/index.js";
</script>

<Story name="Default" asChild>
	<EmptyState
		title="No grocery lists yet"
		description="Create a grocery list to start adding items."
		icon={ShoppingCart}
	/>
</Story>

<Story name="With action" asChild>
	<EmptyState
		title="No grocery lists yet"
		description="Create a grocery list to start adding items."
		icon={ShoppingCart}
	>
		{#snippet action()}
			<Button>
				<Plus />
				New list
			</Button>
		{/snippet}
	</EmptyState>
</Story>
