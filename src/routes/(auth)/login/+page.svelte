<script lang="ts">
	import { goto } from "$app/navigation";
	import Bell from "phosphor-svelte/lib/Bell";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { handleSubscribe } from "$lib/notificationManager";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import { errorMessage } from "$lib/tools.js";

	let inviteCodeValue = $state("");
	let statusMessage = $state("");
	let notificationsPanelOpen = $state(false);
	let parsedInviteCode = $state<number | null>(null);
	let subscribing = $state(false);

	const handleSubmitCode = (event: SubmitEvent) => {
		event.preventDefault();
		const trimmed = inviteCodeValue.trim();

		if (trimmed.length === 0) {
			statusMessage = "Enter your invite code to continue.";
			return;
		}

		const code = Number.parseInt(trimmed);
		if (!/^\d+$/.test(trimmed) || Number.isNaN(code)) {
			statusMessage = `"${inviteCodeValue}" is not a valid numeric invite code.`;
			return;
		}

		statusMessage = "";
		parsedInviteCode = code;
		localStorage.setItem("userId", code.toString());
		notificationsPanelOpen = true;
	};

	const subscribeUser = async () => {
		if (parsedInviteCode === null || subscribing) return;
		subscribing = true;
		try {
			await handleSubscribe(parsedInviteCode);
			await goto("/");
		} catch (error) {
			statusMessage = errorMessage(error);
		} finally {
			subscribing = false;
		}
	};
</script>

<div class="w-full max-w-sm">
	<div class="mb-6 space-y-1 text-center">
		<h1 class="text-2xl font-semibold tracking-tight">Welcome to Sorrel</h1>
		<p class="text-muted-foreground text-sm">
			Menus, meal plans, and grocery lists in one place.
		</p>
	</div>

	<Card.Root>
		{#if !notificationsPanelOpen}
			<Card.Header>
				<Card.Title>Enter your invite code</Card.Title>
				<Card.Description>
					We use invite codes to connect you to the people sharing menus and lists with you.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-3">
				<form class="space-y-4" onsubmit={handleSubmitCode}>
					<LabeledInput
						id="invite-code"
						label="Invite code"
						placeholder="e.g. 12345"
						inputmode="numeric"
						bind:value={inviteCodeValue}
						error={statusMessage || undefined}
					/>
					<Button type="submit" class="w-full">Continue</Button>
				</form>
			</Card.Content>
		{:else}
			<Card.Header>
				<Card.Title>Stay in the loop</Card.Title>
				<Card.Description>
					Allow notifications so we can let you know when a menu or grocery list is shared with
					you.
				</Card.Description>
			</Card.Header>
			<Card.Content class="mt-3 flex flex-col items-center gap-4">
				<Bell class="size-10" weight="duotone" />
				<Button class="w-full" onclick={subscribeUser} disabled={subscribing}>
					{#if subscribing}
						<Spinner class="animate-spin" />
					{/if}
					Enable notifications
				</Button>
				{#if statusMessage}
					<p class="text-destructive text-center text-xs">{statusMessage}</p>
				{/if}
				<Button variant="ghost" size="sm" class="w-full" onclick={() => goto("/")}>
					Continue without notifications
				</Button>
			</Card.Content>
		{/if}
	</Card.Root>
</div>
