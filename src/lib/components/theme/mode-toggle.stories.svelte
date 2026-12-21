<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import ModeToggle from "./mode-toggle.svelte";

	const { Story } = defineMeta({
		title: "Theme/ModeToggle",
		component: ModeToggle,
	});
</script>

<Story name="Default" />
