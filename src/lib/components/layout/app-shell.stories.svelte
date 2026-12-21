<script module lang="ts">
	import { defineMeta } from "@storybook/addon-svelte-csf";
	import AppShell from "./app-shell.svelte";

	const { Story } = defineMeta({
		title: "Layout/AppShell",
		component: AppShell,
	});
</script>

<Story name="Default" asChild>
	<AppShell>
		<div class="space-y-2">
			<h1 class="text-lg font-semibold">Shared with you</h1>
			<p class="text-muted-foreground text-sm">
				AppShell provides the top navigation on desktop and the bottom bar on mobile.
			</p>
		</div>
	</AppShell>
</Story>
