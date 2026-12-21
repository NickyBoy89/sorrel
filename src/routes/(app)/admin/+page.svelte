<script lang="ts">
	import { onMount } from "svelte";
	import Plus from "phosphor-svelte/lib/Plus";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import Oven from "phosphor-svelte/lib/Oven";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import MenuCard from "$lib/components/menu/menu-card.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { Menu } from "$lib/menu.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	let menus = $state<Array<Menu>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let creating = $state(false);

	const menuApi = new MenuApi(APIUrl);

	const load = async () => {
		loading = true;
		error = null;
		try {
			menus = await menuApi.findAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(load);

	const createMenu = async () => {
		if (creating) return;
		creating = true;
		try {
			await menuApi.create("New menu", new Date());
			toastSuccess("Menu created");
			await load();
		} catch (err) {
			toastError(errorMessage(err));
		} finally {
			creating = false;
		}
	};
</script>

<PageHeader title="Manage menus" description="Create menus and edit their dishes.">
	{#snippet actions()}
		<Button onclick={createMenu} disabled={creating}>
			{#if creating}
				<Spinner class="animate-spin" />
			{:else}
				<Plus />
			{/if}
			New menu
		</Button>
	{/snippet}
</PageHeader>

{#if loading}
	<LoadingState rows={3} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load menus" />
		<Button variant="outline" onclick={load}>Try again</Button>
	</div>
{:else if menus.length === 0}
	<EmptyState
		title="No menus yet"
		description="Create your first menu to start adding dishes."
		icon={Oven}
	>
		{#snippet action()}
			<Button onclick={createMenu} disabled={creating}>
				<Plus />
				New menu
			</Button>
		{/snippet}
	</EmptyState>
{:else}
	<div class="space-y-3">
		{#each menus as menu (menu.id)}
			<MenuCard {menu} canEdit onchange={load} />
		{/each}
	</div>
{/if}
