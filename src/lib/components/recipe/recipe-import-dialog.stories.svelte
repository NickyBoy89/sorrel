<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import RecipeImportDialog from "./recipe-import-dialog.svelte";

	const { Story } = defineMeta({
		title: "Recipe/RecipeImportDialog",
		component: RecipeImportDialog,
	});
</script>

<Story name="Open" asChild>
	<RecipeImportDialog open onimport={async () => {}} />
</Story>
