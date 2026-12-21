<script lang="ts">
	import { onMount } from "svelte";
	import List from "phosphor-svelte/lib/List";
	import Oven from "phosphor-svelte/lib/Oven";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import { GroceryListApi } from "$lib/api/groceryList.js";
	import { UsersApi } from "$lib/api/users.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import MenuCard from "$lib/components/menu/menu-card.svelte";
	import GroceryListCard from "$lib/components/grocery/grocery-list-card.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { Menu } from "$lib/menu.js";
	import type { GroceryList } from "$lib/grocery_list.js";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";

	let user = $state<User | null>(null);
	let menus = $state<Array<Menu>>([]);
	let groceryLists = $state<Array<GroceryList>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	const menuApi = new MenuApi(APIUrl);
	const groceryListApi = new GroceryListApi(APIUrl);
	const usersApi = new UsersApi(APIUrl);

	const load = async () => {
		loading = true;
		error = null;
		try {
			const rawUserId = localStorage.getItem("userId");
			const parsedUserId =
				rawUserId === null ? null : Number.parseInt(rawUserId);
			const [userResult, menuResult, listResult] = await Promise.all([
				parsedUserId === null || Number.isNaN(parsedUserId)
					? Promise.resolve(null)
					: usersApi.find(parsedUserId),
				menuApi.findAll(),
				groceryListApi.findAll(),
			]);
			user = userResult;
			menus = menuResult;
			groceryLists = listResult;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(load);
</script>

<PageHeader
	title="Shared with you"
	description={user ? `Welcome back, ${user.display_name}.` : "Your menus and grocery lists."}
/>

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load your dashboard" />
		<Button variant="outline" onclick={load}>Try again</Button>
	</div>
{:else}
	<div class="space-y-8">
		<section class="space-y-3">
			<div>
				<h2 class="text-sm font-semibold">Menus</h2>
				<p class="text-muted-foreground text-xs">Menus that have been published for you.</p>
			</div>
			{#if menus.length === 0}
				<EmptyState
					title="No menus yet"
					description="When someone shares a menu with you, it will appear here."
					icon={Oven}
				/>
			{:else}
				<div class="space-y-3">
					{#each menus as menu (menu.id)}
						<MenuCard {menu} onchange={load} />
					{/each}
				</div>
			{/if}
		</section>

		<section class="space-y-3">
			<div class="flex items-end justify-between gap-2">
				<div>
					<h2 class="text-sm font-semibold">Grocery lists</h2>
					<p class="text-muted-foreground text-xs">Lists you can shop from or share.</p>
				</div>
				<Button href="/grocery_lists/" variant="outline" size="sm">Manage</Button>
			</div>
			{#if groceryLists.length === 0}
				<EmptyState
					title="No grocery lists yet"
					description="Create a grocery list to start planning your shop."
					icon={List}
				/>
			{:else}
				<div class="space-y-3">
					{#each groceryLists as list (list.id)}
						<GroceryListCard {list} onchange={load} />
					{/each}
				</div>
			{/if}
		</section>
	</div>
{/if}
