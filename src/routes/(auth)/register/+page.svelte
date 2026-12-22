<script lang="ts">
	import { onMount } from "svelte";
	import { goto } from "$app/navigation";
	import Bell from "phosphor-svelte/lib/Bell";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { AuthApi } from "$lib/api/auth.js";
	import { handleSubscribe } from "$lib/notificationManager.js";
	import { setSession } from "$lib/session.js";
	import MemberDetailsForm from "$lib/components/auth/member-details-form.svelte";
	import MemberIdReveal from "$lib/components/auth/member-id-reveal.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import type { MemberDetails, User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";

	const authApi = new AuthApi(APIUrl);

	let inviteCode = $state("");
	let codeLoaded = $state(false);
	let step = $state<"details" | "notifications" | "done">("details");
	let registeredUser = $state<User | null>(null);
	let error = $state<string | null>(null);
	let submitting = $state(false);
	let subscribing = $state(false);

	onMount(() => {
		const params = new URLSearchParams(window.location.search);
		inviteCode = params.get("code")?.trim().toUpperCase() ?? "";
		codeLoaded = true;
	});

	const createAccount = async (details: MemberDetails) => {
		if (submitting) return;
		if (inviteCode.length === 0) {
			error = "Your invitation code is missing. Please start again with your code.";
			return;
		}

		submitting = true;
		error = null;
		try {
			const response = await authApi.register({
				invite_code: inviteCode,
				first_name: details.first_name,
				last_name: details.last_name,
				consent: details.consent,
			});
			setSession(response.session_token, response.user.id);
			registeredUser = response.user;
			step = "notifications";
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	};

	const enableNotifications = async () => {
		if (registeredUser === null || subscribing) return;
		subscribing = true;
		error = null;
		try {
			await handleSubscribe(registeredUser.id);
			step = "done";
		} catch (err) {
			error = errorMessage(err);
		} finally {
			subscribing = false;
		}
	};
</script>

<div class="w-full max-w-md">
	{#if !codeLoaded}
		<p class="text-muted-foreground text-center text-sm">Loading…</p>
	{:else if inviteCode.length === 0}
		<Card.Root>
			<Card.Header>
				<Card.Title>Invitation code needed</Card.Title>
				<Card.Description>
					Start again by entering the 8-character invitation code from your administrator.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-3">
				<Button class="w-full" size="lg" href="/login/">Back to start</Button>
			</Card.Content>
		</Card.Root>
	{:else if step === "details"}
		<div class="mb-4 space-y-1 text-center">
			<p class="text-muted-foreground text-xs font-medium uppercase tracking-wide">Step 1 of 3</p>
			<h1 class="text-2xl font-semibold tracking-tight">Create your account</h1>
			<p class="text-muted-foreground text-sm">Tell us your name so we know who you are.</p>
		</div>
		<Card.Root>
			<Card.Header>
				<Card.Title>Your details</Card.Title>
				<Card.Description>
					Use your real first and last name. You will use your last name to sign in later.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-3">
				<MemberDetailsForm
					submitting={submitting}
					submitLabel="Create my account"
					{error}
					onsubmit={createAccount}
				/>
			</Card.Content>
		</Card.Root>
	{:else if step === "notifications"}
		<div class="mb-4 space-y-1 text-center">
			<p class="text-muted-foreground text-xs font-medium uppercase tracking-wide">Step 2 of 3</p>
			<h1 class="text-2xl font-semibold tracking-tight">Stay up to date</h1>
			<p class="text-muted-foreground text-sm">Notifications are optional.</p>
		</div>
		<Card.Root>
			<Card.Header>
				<Card.Title>Turn on notifications</Card.Title>
				<Card.Description>
					Allow notifications so Sorrel can let you know when a menu or grocery list is shared
					with you.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-3 flex flex-col items-center gap-4">
				<Bell class="size-10" weight="duotone" />
				{#if error}
					<ErrorAlert message={error} title="Could not enable notifications" />
				{/if}
				<Button class="w-full" size="lg" onclick={enableNotifications} disabled={subscribing}>
					{#if subscribing}
						<Spinner class="animate-spin" />
					{/if}
					Enable notifications
				</Button>
				<Button
					variant="ghost"
					class="w-full"
					onclick={() => {
						error = null;
						step = "done";
					}}
					disabled={subscribing}
				>
					Skip for now
				</Button>
			</Card.Content>
		</Card.Root>
	{:else if registeredUser !== null}
		<div class="mb-4 space-y-1 text-center">
			<p class="text-muted-foreground text-xs font-medium uppercase tracking-wide">Step 3 of 3</p>
		</div>
		<MemberIdReveal user={registeredUser} oncontinue={() => goto("/")} />
	{/if}
</div>
