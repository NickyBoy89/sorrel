<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import ShareDialog from "./share-dialog.svelte";

	const { Story } = defineMeta({
		title: "Grocery/ShareDialog",
		component: ShareDialog,
	});
</script>

<script lang="ts">
	import type { User } from "$lib/system.js";

	const users: Array<User> = [
		{ id: 1, display_name: "Alex" },
		{ id: 2, display_name: "Priya" },
		{ id: 3, display_name: "Sam" },
	];
</script>

<Story name="Open" asChild>
	<ShareDialog
		open
		title="Share Weekly shop"
		users={users}
		onshare={() => {}}
	/>
</Story>

<Story name="Loading" asChild>
	<ShareDialog open title="Share Weekly shop" users={[]} loading onshare={() => {}} />
</Story>
