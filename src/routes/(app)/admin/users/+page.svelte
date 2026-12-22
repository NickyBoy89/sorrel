<script lang="ts">
	import { onMount } from "svelte";
	import Check from "phosphor-svelte/lib/Check";
	import Copy from "phosphor-svelte/lib/Copy";
	import Plus from "phosphor-svelte/lib/Plus";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import UserPlus from "phosphor-svelte/lib/UserPlus";
	import Users from "phosphor-svelte/lib/Users";
	import { APIUrl } from "$lib/constants.js";
	import { AdminApi } from "$lib/api/admin.js";
	import type { Invite } from "$lib/api/auth.js";
	import type { EnrollmentStatus, User } from "$lib/system.js";
	import PageHeader from "$lib/components/layout/page-header.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import { errorMessage } from "$lib/tools.js";

	let users = $state<Array<User>>([]);
	let invites = $state<Array<Invite>>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let inviteError = $state<string | null>(null);
	let actionError = $state<string | null>(null);
	let creatingInvite = $state(false);
	let updatingUserId = $state<number | null>(null);
	let copiedCode = $state<string | null>(null);
	let now = $state(Date.now());

	const adminApi = new AdminApi(APIUrl);

	const load = async () => {
		loading = true;
		error = null;
		try {
			const [loadedUsers, loadedInvites] = await Promise.all([
				adminApi.listUsers(),
				adminApi.listInvites(),
			]);
			users = loadedUsers;
			invites = loadedInvites;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	};

	onMount(() => {
		void load();
		const timer = window.setInterval(() => {
			now = Date.now();
		}, 1000);
		return () => window.clearInterval(timer);
	});

	const activeInvites = $derived(
		invites
			.filter((invite) => Date.parse(invite.expires_at) > now)
			.sort((a, b) => Date.parse(a.expires_at) - Date.parse(b.expires_at)),
	);

	const secondsRemaining = (expiresAt: string): number =>
		Math.max(0, Math.ceil((Date.parse(expiresAt) - now) / 1000));

	const formatRemaining = (totalSeconds: number): string => {
		const minutes = Math.floor(totalSeconds / 60);
		const seconds = totalSeconds % 60;
		return `${minutes}:${seconds.toString().padStart(2, "0")}`;
	};

	const fullName = (user: User): string =>
		[user.first_name, user.last_name].filter((part) => part.length > 0).join(" ") ||
		user.display_name;

	const createInvite = async () => {
		if (creatingInvite) return;
		creatingInvite = true;
		inviteError = null;
		try {
			const invite = await adminApi.createInvite();
			invites = [...invites.filter((existing) => existing.code !== invite.code), invite];
		} catch (err) {
			inviteError = errorMessage(err);
		} finally {
			creatingInvite = false;
		}
	};

	const copyInviteCode = async (code: string) => {
		try {
			await navigator.clipboard.writeText(code);
			copiedCode = code;
			setTimeout(() => {
				if (copiedCode === code) copiedCode = null;
			}, 2000);
		} catch {
			copiedCode = null;
		}
	};

	const toggleStatus = async (user: User) => {
		if (updatingUserId !== null) return;
		updatingUserId = user.id;
		actionError = null;
		try {
			const nextStatus: EnrollmentStatus =
				user.enrollment_status === "active" ? "paused" : "active";
			const updated = await adminApi.setUserStatus(user.id, nextStatus);
			users = users.map((existing) => (existing.id === updated.id ? updated : existing));
		} catch (err) {
			actionError = errorMessage(err);
		} finally {
			updatingUserId = null;
		}
	};
</script>

<PageHeader title="Users" description="Manage accounts and invitation codes." />

{#if loading}
	<LoadingState rows={4} />
{:else if error}
	<div class="space-y-3">
		<ErrorAlert message={error} title="Could not load users" />
		<Button variant="outline" onclick={load}>Try again</Button>
	</div>
{:else}
	<div class="space-y-4">
		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">Create an invitation code</Card.Title>
				<Card.Description>
					Give this code to the person who should join. It works once and expires after 15 minutes.
				</Card.Description>
			</Card.Header>
			<Card.Content class="space-y-3">
				<Button onclick={createInvite} disabled={creatingInvite}>
					{#if creatingInvite}
						<Spinner class="animate-spin" />
					{:else}
						<Plus />
					{/if}
					Create invitation code
				</Button>

				{#if inviteError}
					<ErrorAlert message={inviteError} title="Could not create a code" />
				{/if}

				{#if activeInvites.length > 0}
					<ul class="space-y-2">
						{#each activeInvites as invite (invite.code)}
							<li
								class="flex flex-col gap-2 border bg-muted/40 p-3 sm:flex-row sm:items-center sm:justify-between"
							>
								<div class="space-y-1">
									<p class="font-mono text-2xl font-bold tracking-[0.2em]">{invite.code}</p>
									<p class="text-xs text-muted-foreground">
										Expires in
										<span
											class={secondsRemaining(invite.expires_at) <= 60
												? "font-medium text-destructive"
												: "font-medium"}
										>
											{formatRemaining(secondsRemaining(invite.expires_at))}
										</span>
									</p>
								</div>
								<Button
									variant="outline"
									size="sm"
									onclick={() => copyInviteCode(invite.code)}
									class="w-fit"
								>
									{#if copiedCode === invite.code}
										<Check />
										Copied
									{:else}
										<Copy />
										Copy code
									{/if}
								</Button>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="text-sm text-muted-foreground">There are no active codes right now.</p>
				{/if}
			</Card.Content>
		</Card.Root>

		<Card.Root>
			<Card.Header>
				<Card.Title class="text-base">Add a user yourself</Card.Title>
				<Card.Description>
					Create an account on behalf of someone else. You will get their member ID to hand over to
					them.
				</Card.Description>
			</Card.Header>
			<Card.Content>
				<Button variant="outline" href="/admin/users/add/">
					<UserPlus />
					Add someone
				</Button>
			</Card.Content>
		</Card.Root>

		<PageHeader title="All users" description="Full name, member ID, and enrollment status." />

		{#if actionError}
			<ErrorAlert message={actionError} title="Could not update the account" />
		{/if}

		{#if users.length === 0}
			<EmptyState
				title="No users yet"
				description="Users appear here once they have been added."
				icon={Users}
			/>
		{:else}
			<Card.Root class="py-2">
				<ul class="divide-y">
					{#each users as user (user.id)}
						<li
							class="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
						>
							<div class="min-w-0">
								<p class="truncate text-sm font-medium">{fullName(user)}</p>
								<p class="text-xs text-muted-foreground">
									Member ID <span class="font-mono">{user.id}</span>
								</p>
							</div>
							<div class="flex items-center gap-2">
								<Badge variant={user.enrollment_status === "active" ? "default" : "secondary"}>
									{user.enrollment_status === "active" ? "Active" : "Paused"}
								</Badge>
								<Button
									variant="outline"
									size="sm"
									onclick={() => toggleStatus(user)}
									disabled={updatingUserId !== null}
								>
									{#if updatingUserId === user.id}
										<Spinner class="animate-spin" />
									{/if}
									{user.enrollment_status === "active" ? "Pause" : "Activate"}
								</Button>
							</div>
						</li>
					{/each}
				</ul>
			</Card.Root>
		{/if}
	</div>
{/if}
