<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import Gear from "phosphor-svelte/lib/Gear";
	import SignOut from "phosphor-svelte/lib/SignOut";
	import UserIcon from "phosphor-svelte/lib/User";
	import { APIUrl } from "$lib/constants.js";
	import { UsersApi } from "$lib/api/users.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import ModeToggle from "$lib/components/theme/mode-toggle.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";

	let user = $state<User | null>(null);
	let userId = $state<number | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);

	const usersApi = new UsersApi(APIUrl);

	onMount(async () => {
		const rawUserId = localStorage.getItem("userId");
		if (rawUserId === null) {
			error = "You are not signed in yet.";
			loading = false;
			return;
		}

		const parsed = Number.parseInt(rawUserId);
		if (Number.isNaN(parsed)) {
			error = "Your saved invite code is invalid.";
			loading = false;
			return;
		}

		userId = parsed;
		try {
			user = await usersApi.find(parsed);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});

	const logIn = () => {
		void goto("/auth/login/");
	};

	const logOut = () => {
		localStorage.removeItem("userId");
		void goto("/login/");
	};
</script>

<PageHeader title="Profile" description="Your account and app preferences." />

{#if loading}
	<LoadingState rows={2} />
{:else}
	<div class="space-y-4">
		{#if error}
			<ErrorAlert message={error} title="Could not load your profile" />
		{/if}

		<Card.Root>
			<Card.Header>
				<Card.Title class="flex items-center gap-2 text-base">
					<UserIcon />
					{user?.display_name ?? "Signed in"}
				</Card.Title>
				<Card.Description>
					{#if userId !== null}
						Invite code: <span class="font-mono">{userId}</span>
					{:else}
						Not signed in
					{/if}
				</Card.Description>
			</Card.Header>
		</Card.Root>

		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">Appearance</Card.Title>
				<Card.Description>
					Choose light, dark, or match your device setting.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-2 flex items-center justify-between gap-3">
				<span class="text-sm">Theme</span>
				<ModeToggle />
			</Card.Content>
		</Card.Root>

		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">Shortcuts</Card.Title>
			</Card.Header>
			<Card.Content class="mt-2 flex flex-col gap-2">
				<Button variant="outline" href="/admin/" class="justify-start">
					<Gear />
					Manage menus and users
				</Button>
				<Button variant="outline" onclick={logIn} class="justify-start">
					Log in again
				</Button>
				<Button variant="destructive" onclick={logOut} class="justify-start">
					<SignOut />
					Sign out
				</Button>
			</Card.Content>
		</Card.Root>
	</div>
{/if}
