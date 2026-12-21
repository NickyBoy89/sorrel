<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import GroceryListCard from "./grocery-list-card.svelte";

	const { Story } = defineMeta({
		title: "Grocery/GroceryListCard",
		component: GroceryListCard,
	});
</script>

<script lang="ts">
	import { GroceryList } from "$lib/grocery_list.js";

	const sampleList = GroceryList.parse({ id: 1, name: "Weekly shop" });
	const untitledList = GroceryList.parse({ id: 2 });
</script>

<Story name="Default" asChild>
	<GroceryListCard list={sampleList} initialCount={4} />
</Story>

<Story name="Untitled" asChild>
	<GroceryListCard list={untitledList} initialCount={0} />
</Story>
