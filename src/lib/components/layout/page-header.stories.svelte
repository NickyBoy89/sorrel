<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import PageHeader from "./page-header.svelte";

	const { Story } = defineMeta({
		title: "Layout/PageHeader",
		component: PageHeader,
	});
</script>

<script lang="ts">
	import Plus from "phosphor-svelte/lib/Plus";
	import { Button } from "$lib/components/ui/button/index.js";
</script>

<Story name="Default" asChild>
	<PageHeader
		title="Grocery lists"
		description="Plan what you need and share lists with others."
	/>
</Story>

<Story name="With back and actions" asChild>
	<PageHeader
		title="Edit menu"
		description="Add and arrange dishes on this menu."
		backHref="/admin/"
		backLabel="All menus"
	>
		{#snippet actions()}
			<Button size="sm">
				<Plus />
				New item
			</Button>
		{/snippet}
	</PageHeader>
</Story>
