<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import Gear from "phosphor-svelte/lib/Gear";
	import SignOut from "phosphor-svelte/lib/SignOut";
	import UserIcon from "phosphor-svelte/lib/User";
	import { APIUrl } from "$lib/constants.js";
	import { AuthApi } from "$lib/api/auth.js";
	import { clearSession } from "$lib/session.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import ModeToggle from "$lib/components/theme/mode-toggle.svelte";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";

	let user = $state<User | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let signingOut = $state(false);

	const authApi = new AuthApi(APIUrl);

	onMount(async () => {
		try {
			user = await authApi.me();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	});

	const fullName = $derived(
		user === null
			? ""
			: [user.first_name, user.last_name].filter((part) => part.length > 0).join(" ") ||
					user.display_name,
	);

	const logOut = async () => {
		if (signingOut) return;
		signingOut = true;
		try {
			await authApi.logout();
		} catch (err) {
			console.error("Sign out request failed", err);
		} finally {
			clearSession();
			signingOut = false;
			void goto("/login/");
		}
	};
</script>

<PageHeader title="Profile" description="Your account and app preferences." />

{#if loading}
	<LoadingState rows={2} />
{:else}
	<div class="space-y-4">
		{#if error}
			<ErrorAlert message={error} title="Could not load your profile" />
			<Button variant="outline" href="/signin/">Go to sign in</Button>
		{/if}

		<Card.Root>
			<Card.Header>
				<Card.Title class="flex items-center gap-2 text-base">
					<UserIcon />
					{fullName || "Signed in"}
				</Card.Title>
				<Card.Description>
					{#if user !== null}
						<span class="inline-flex flex-wrap items-center gap-2">
							Member ID: <span class="font-mono text-foreground">{user.id}</span>
							<Badge variant={user.enrollment_status === "active" ? "default" : "secondary"}>
								{user.enrollment_status === "active" ? "Active" : "Paused"}
							</Badge>
						</span>
					{:else}
						Not signed in
					{/if}
				</Card.Description>
			</Card.Header>
		</Card.Root>

		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">Appearance</Card.Title>
				<Card.Description>Choose light, dark, or match your device setting.</Card.Description>
			</Card.Header>
			<Card.Content class="mt-2 flex items-center justify-between gap-3">
				<span class="text-sm">Theme</span>
				<ModeToggle />
			</Card.Content>
		</Card.Root>

		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">Account</Card.Title>
				<Card.Description>
					Signing out will ask for your last name and member ID the next time you sign in.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-2 flex flex-col gap-2">
				{#if user?.is_admin}
					<Button variant="outline" href="/admin/" class="justify-start">
						<Gear />
						Manage menus and users
					</Button>
				{/if}
				<Button
					variant="destructive"
					onclick={logOut}
					disabled={signingOut}
					class="justify-start"
				>
					<SignOut />
					{signingOut ? "Signing out…" : "Sign out"}
				</Button>
			</Card.Content>
		</Card.Root>
	</div>
{/if}
