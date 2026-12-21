<script lang="ts">
	import { onMount } from "svelte";
	import Users from "phosphor-svelte/lib/Users";
	import { APIUrl } from "$lib/constants.js";
	import { UsersApi } from "$lib/api/users.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";

	let users = $state<Array<User>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

	const usersApi = new UsersApi(APIUrl);

	const load = async () => {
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
</script>

<PageHeader title="Users" description="Everyone who can receive shared menus and grocery lists." />

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load users" />
		<Button variant="outline" onclick={load}>Try again</Button>
	</div>
{:else if users.length === 0}
	<EmptyState title="No users yet" description="Users appear here once they have been added." icon={Users} />
{:else}
	<Card.Root class="py-2">
		<ul class="divide-y">
			{#each users as user (user.id)}
				<li class="flex items-center justify-between gap-3 px-4 py-2.5">
					<span class="text-sm">{user.display_name}</span>
					<Badge variant="ghost">#{user.id}</Badge>
				</li>
			{/each}
		</ul>
	</Card.Root>
{/if}
