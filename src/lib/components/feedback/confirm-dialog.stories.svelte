<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import ConfirmDialog from "./confirm-dialog.svelte";

	const { Story } = defineMeta({
		title: "Feedback/ConfirmDialog",
		component: ConfirmDialog,
	});
</script>

<Story name="Open" asChild>
	<ConfirmDialog
		open
		title="Delete grocery list?"
		description="Weekly shop and all of its items will be permanently deleted."
		confirmLabel="Delete list"
		onconfirm={() => {}}
	/>
</Story>
