<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/state";
	import Check from "phosphor-svelte/lib/Check";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import Users from "phosphor-svelte/lib/Users";
	import X from "phosphor-svelte/lib/X";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import { UsersApi } from "$lib/api/users.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import { Checkbox } from "$lib/components/ui/checkbox/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	type ShareStatus = "pending" | "success" | "error";

	let menuId = $state<number | null>(null);
	let users = $state<Array<User>>([]);
	let selected = $state<Array<number>>([]);
	let statuses = $state<Record<string, ShareStatus>>({});
	let loading = $state(true);
	let error = $state<string | null>(null);
	let sharing = $state(false);

	const menuApi = new MenuApi(APIUrl);
	const usersApi = new UsersApi(APIUrl);

	const load = async () => {
		const rawId = page.url.searchParams.get("menu-id");
		const parsed = rawId === null ? Number.NaN : Number.parseInt(rawId);
		if (Number.isNaN(parsed)) {
			error = "No menu was specified to share.";
			loading = false;
			return;
		}
		menuId = parsed;
		loading = true;
		error = null;
		try {
			users = await usersApi.findAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(load);

	const toggleUser = (userId: number, checked: boolean) => {
		if (checked) {
			if (!selected.includes(userId)) {
				selected = [...selected, userId];
			}
		} else {
			selected = selected.filter((id) => id !== userId);
		}
	};

	const handleShare = async () => {
		if (menuId === null || selected.length === 0 || sharing) return;
		sharing = true;
		statuses = Object.fromEntries(selected.map((id) => [String(id), "pending"]));
		try {
			const response = await menuApi.share(menuId, selected);
			const next: Record<string, ShareStatus> = {};
			for (const userId of selected) {
				const key = String(userId);
				next[key] = response[key] ? "success" : "error";
			}
			statuses = next;
			const failures = Object.values(next).filter((status) => status === "error").length;
			if (failures === 0) {
				toastSuccess("Menu shared");
			} else {
				toastError(
					`${failures} notification${failures === 1 ? "" : "s"} could not be sent.`,
				);
			}
		} catch (err) {
			statuses = {};
			toastError(errorMessage(err));
		} finally {
			sharing = false;
		}
	};
</script>

<PageHeader
	title="Share menu"
	description="Pick the people who should receive this menu."
	backHref="/admin/"
	backLabel="All menus"
>
	{#snippet actions()}
		<Button onclick={handleShare} disabled={sharing || selected.length === 0 || menuId === null}>
			{#if sharing}
				<Spinner class="animate-spin" />
			{/if}
			Share
		</Button>
	{/snippet}
</PageHeader>

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load users" />
		{#if menuId !== null}
			<Button variant="outline" onclick={load}>Try again</Button>
		{/if}
	</div>
{:else if users.length === 0}
	<EmptyState
		title="No users found"
		description="There are no other accounts to share this menu with."
		icon={Users}
	/>
{:else}
	<Card.Root class="py-2">
		<ul class="divide-y">
			{#each users as user (user.id)}
				<li class="flex items-center gap-3 px-4 py-2.5">
					<Checkbox
						id={`share-menu-user-${user.id}`}
						checked={selected.includes(user.id)}
						onCheckedChange={(checked) => toggleUser(user.id, checked)}
						disabled={sharing}
					/>
					<Label for={`share-menu-user-${user.id}`} class="flex-1 cursor-pointer">
						{user.display_name}
					</Label>
					<Badge variant="ghost">#{user.id}</Badge>
					{#if statuses[String(user.id)] === "pending"}
						<Spinner class="text-muted-foreground size-4 animate-spin" />
					{:else if statuses[String(user.id)] === "success"}
						<Check class="text-primary size-4" />
					{:else if statuses[String(user.id)] === "error"}
						<X class="text-destructive size-4" />
					{/if}
				</li>
			{/each}
		</ul>
	</Card.Root>
{/if}
