<script lang="ts">
	import { goto } from "$app/navigation";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { AuthApi } from "$lib/api/auth.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import { errorMessage } from "$lib/tools.js";

	let inviteCodeValue = $state("");
	let error = $state<string | null>(null);
	let submitting = $state(false);

	const authApi = new AuthApi(APIUrl);

	const handleSubmitCode = async (event: SubmitEvent) => {
		event.preventDefault();
		if (submitting) return;

		const normalized = inviteCodeValue.trim().toUpperCase().replaceAll(" ", "");
		inviteCodeValue = normalized;

		if (!/^[A-Z0-9]{8}$/.test(normalized)) {
			error = "Enter the 8-character invitation code from your administrator.";
			return;
		}

		error = null;
		submitting = true;
		try {
			await authApi.validateInvite(normalized);
			await goto(`/register/?code=${encodeURIComponent(normalized)}`);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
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
		<Card.Header>
			<Card.Title>Enter your invitation code</Card.Title>
			<Card.Description>
				Ask your administrator for an 8-character code. Each code works once and expires after
				15 minutes.
			</Card.Description>
		</Card.Header>
		<Card.Content class="mt-3">
			<form class="space-y-4" onsubmit={handleSubmitCode}>
				<LabeledInput
					id="invite-code"
					label="Invitation code"
					placeholder="ABCD2345"
					autocomplete="one-time-code"
					autocapitalize="characters"
					spellcheck={false}
					maxlength={8}
					inputClass="text-center font-mono text-lg tracking-[0.25em] uppercase"
					bind:value={inviteCodeValue}
					disabled={submitting}
					error={error ?? undefined}
				/>
				<Button type="submit" class="w-full" size="lg" disabled={submitting}>
					{#if submitting}
						<Spinner class="animate-spin" />
					{/if}
					Continue
				</Button>
			</form>
		</Card.Content>
		<Card.Footer class="justify-center">
			<Button variant="link" href="/signin/" class="text-sm">
				Already have an account? Sign in
			</Button>
		</Card.Footer>
	</Card.Root>
</div>
