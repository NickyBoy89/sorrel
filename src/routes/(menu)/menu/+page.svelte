<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import ArrowLeft from "phosphor-svelte/lib/ArrowLeft";
	import Oven from "phosphor-svelte/lib/Oven";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import PageContainer from "$lib/components/layout/page-container.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import MenuRenderer from "$lib/components/menu/menu-renderer.svelte";
	import ModeToggle from "$lib/components/theme/mode-toggle.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { Menu, MenuItem } from "$lib/menu.js";
	import { itemsToSections } from "$lib/menu.js";
	import { errorMessage, toJsDate } from "$lib/tools.js";

	let menuId = $state<number | null>(null);
	let menu = $state<Menu | null>(null);
	let items = $state<Array<MenuItem>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	const menuApi = new MenuApi(APIUrl);
	const sections = $derived(itemsToSections(items));

	const load = async () => {
		if (menuId === null) return;
		loading = true;
		error = null;
		try {
			const [menuResult, itemResult] = await Promise.all([
				menuApi.find(menuId),
				menuApi.findItems(menuId),
			]);
			menu = menuResult;
			items = itemResult;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(async () => {
		const rawId = page.url.searchParams.get("menu-id");
		const parsed = rawId === null ? Number.NaN : Number.parseInt(rawId);
		if (Number.isNaN(parsed)) {
			error = "No menu was specified.";
			loading = false;
			return;
		}
		menuId = parsed;
		await load();
	});
</script>

<div class="min-h-svh bg-background text-foreground">
	<div class="print:hidden">
		<PageContainer class="flex max-w-3xl items-center justify-between gap-2 py-3">
			<Button variant="ghost" size="sm" href="/" class="-ml-2">
				<ArrowLeft />
				Back
			</Button>
			<ModeToggle />
		</PageContainer>
	</div>

	<PageContainer class="max-w-3xl pt-0 pb-10">
		{#if loading}
			<LoadingState rows={5} />
		{:else if error}
			<div class="space-y-3">
				<ErrorAlert message={error} title="Could not load this menu" />
				{#if menuId !== null}
					<Button variant="outline" onclick={load}>Try again</Button>
				{/if}
			</div>
		{:else if menu}
			<MenuRenderer name={menu.name} date={toJsDate(menu.date)} {sections} />
		{:else}
			<EmptyState
				title="Menu not found"
				description="This menu may no longer be available."
				icon={Oven}
			/>
		{/if}
	</PageContainer>
</div>
