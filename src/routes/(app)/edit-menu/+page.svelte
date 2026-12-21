<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import ForkKnife from "phosphor-svelte/lib/ForkKnife";
	import Plus from "phosphor-svelte/lib/Plus";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import MenuItemEditor from "$lib/components/menu/menu-item-editor.svelte";
	import MenuRenderer from "$lib/components/menu/menu-renderer.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { Menu, MenuItem } from "$lib/menu.js";
	import { itemsToSections } from "$lib/menu.js";
	import { errorMessage, formatMenuDate, toJsDate } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let menuId = $state<number | null>(null);
	let menu = $state<Menu | null>(null);
	let items = $state<Array<MenuItem>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let creating = $state(false);

	const menuApi = new MenuApi(APIUrl);
	const menuSections = $derived(itemsToSections(items));

	const load = async () => {
		if (menuId === null) return;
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
		}
	};

	const refreshItems = async () => {
		if (menuId === null) return;
		try {
			items = await menuApi.findItems(menuId);
		} catch (err) {
			toastError(errorMessage(err));
		}
	};

	const retry = async () => {
		loading = true;
		await load();
		loading = false;
	};

	onMount(async () => {
		const rawId = page.url.searchParams.get("menu-id");
		const parsed = rawId === null ? Number.NaN : Number.parseInt(rawId);
		if (Number.isNaN(parsed)) {
			error = "No menu was specified to edit.";
			loading = false;
			return;
		}
		menuId = parsed;
		await load();
		loading = false;
	});

	const createItem = async () => {
		if (menuId === null || creating) return;
		creating = true;
		try {
			await menuApi.createItem(menuId);
			await refreshItems();
			toastSuccess("Menu item added");
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			creating = false;
		}
	};
</script>

<PageHeader
	title={menu?.name ?? "Edit menu"}
	description={menu ? formatMenuDate(toJsDate(menu.date)) : "Add and arrange dishes on this menu."}
	backHref="/admin/"
	backLabel="All menus"
>
	{#snippet actions()}
		<Button size="sm" onclick={createItem} disabled={creating || loading || menuId === null}>
			{#if creating}
				<Spinner class="animate-spin" />
			{:else}
				<Plus />
			{/if}
			New item
		</Button>
	{/snippet}
</PageHeader>

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load menu" />
		{#if menuId !== null}
			<Button variant="outline" onclick={retry}>Try again</Button>
		{/if}
	</div>
{:else if menu}
	<div class="grid grid-cols-1 gap-6 md:grid-cols-2">
		<div class="space-y-3">
			<div>
				<h2 class="text-sm font-semibold">Dishes</h2>
				<p class="text-muted-foreground text-xs">
					Edit a dish and save to update the preview.
				</p>
			</div>
			{#if items.length === 0}
				<EmptyState
					title="No dishes yet"
					description="Add the first dish to build this menu."
					icon={ForkKnife}
				>
					{#snippet action()}
						<Button onclick={createItem} disabled={creating}>
							<Plus />
							New item
						</Button>
					{/snippet}
				</EmptyState>
			{:else}
				<div class="space-y-3">
					{#each items as item (item.id)}
						<MenuItemEditor {item} onchange={refreshItems} />
					{/each}
				</div>
			{/if}
		</div>

		<section class="space-y-2 md:sticky md:top-16 md:self-start">
			<h2 class="text-sm font-semibold">Preview</h2>
			<MenuRenderer name={menu.name} date={toJsDate(menu.date)} sections={menuSections} />
		</section>
	</div>
{/if}
