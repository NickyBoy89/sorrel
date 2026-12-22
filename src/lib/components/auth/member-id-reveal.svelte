<script lang="ts">
	import Check from "phosphor-svelte/lib/Check";
	import Copy from "phosphor-svelte/lib/Copy";
	import type { User } from "$lib/system.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";

	type Props = {
		user: User;
		title?: string;
		description?: string;
		continueLabel?: string;
		oncontinue?: () => void;
	};

	let {
		user,
		title = "You're all set!",
		description = "This is your member ID. You will use it together with your last name to sign in again.",
		continueLabel = "Continue to Sorrel",
		oncontinue,
	}: Props = $props();

	let copied = $state(false);

	const fullName = $derived(
		[user.first_name, user.last_name].filter((part) => part.length > 0).join(" ") ||
			user.display_name,
	);

	const copyMemberId = async () => {
		try {
			await navigator.clipboard.writeText(user.id.toString());
			copied = true;
			setTimeout(() => {
				copied = false;
			}, 2000);
		} catch {
			copied = false;
		}
	};
</script>

<Card.Root>
	<Card.Header class="text-center">
		<Card.Title class="text-xl">{title}</Card.Title>
		<Card.Description>{description}</Card.Description>
	</Card.Header>
	<Card.Content class="space-y-5">
		<div class="bg-muted/40 space-y-1 rounded-none border p-4 text-center">
			<p class="text-muted-foreground text-xs font-medium uppercase tracking-wide">
				Member ID
			</p>
			<p class="font-mono text-4xl font-bold tracking-wider">{user.id}</p>
			<Button variant="ghost" size="sm" class="mt-1" onclick={copyMemberId}>
				{#if copied}
					<Check />
					Copied
				{:else}
					<Copy />
					Copy member ID
				{/if}
			</Button>
		</div>

		<div class="space-y-1 text-center">
			<p class="text-sm font-medium">{fullName}</p>
			<p class="text-muted-foreground text-sm">
				Last name: <span class="font-medium text-foreground">{user.last_name}</span>
			</p>
		</div>

		<p class="text-muted-foreground text-center text-xs">
			Please write down your member ID and keep it somewhere safe.
		</p>

		{#if oncontinue}
			<Button class="w-full" size="lg" onclick={oncontinue}>
				{continueLabel}
			</Button>
		{/if}
	</Card.Content>
</Card.Root>
