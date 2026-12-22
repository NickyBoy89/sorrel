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
		{
			id: 1,
			display_name: "Alex Rivera",
			first_name: "Alex",
			last_name: "Rivera",
			is_admin: true,
			enrollment_status: "active",
		},
		{
			id: 2,
			display_name: "Priya Shah",
			first_name: "Priya",
			last_name: "Shah",
			is_admin: false,
			enrollment_status: "active",
		},
		{
			id: 3,
			display_name: "Sam Lee",
			first_name: "Sam",
			last_name: "Lee",
			is_admin: false,
			enrollment_status: "active",
		},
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
