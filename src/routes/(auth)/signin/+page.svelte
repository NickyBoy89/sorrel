<script lang="ts">
	import { goto } from "$app/navigation";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { AuthApi } from "$lib/api/auth.js";
	import { setSession } from "$lib/session.js";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import { errorMessage } from "$lib/tools.js";

	let lastName = $state("");
	let memberIdValue = $state("");
	let error = $state<string | null>(null);
	let submitting = $state(false);

	const authApi = new AuthApi(APIUrl);

	const handleSubmit = async (event: SubmitEvent) => {
		event.preventDefault();
		if (submitting) return;

		const trimmedLastName = lastName.trim();
		const trimmedId = memberIdValue.trim();
		if (trimmedLastName.length === 0) {
			error = "Enter your last name.";
			return;
		}
		if (!/^\d+$/.test(trimmedId)) {
			error = "Enter your member ID (numbers only).";
			return;
		}
		const memberId = Number.parseInt(trimmedId);
		if (Number.isNaN(memberId) || memberId <= 0) {
			error = "Enter your member ID (numbers only).";
			return;
		}

		error = null;
		submitting = true;
		try {
			const response = await authApi.login(trimmedLastName, memberId);
			setSession(response.session_token, response.user.id);
			await goto("/");
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	};
</script>

<div class="w-full max-w-sm">
	<div class="mb-6 space-y-1 text-center">
		<h1 class="text-2xl font-semibold tracking-tight">Welcome back</h1>
		<p class="text-muted-foreground text-sm">Sign in to see your menus and grocery lists.</p>
	</div>

	<Card.Root>
		<Card.Header>
			<Card.Title>Sign in</Card.Title>
			<Card.Description>
				Use your last name and member ID. You do not need a password.
			</Card.Description>
		</Card.Header>
		<Card.Content class="mt-3">
			<form class="space-y-4" onsubmit={handleSubmit}>
				<LabeledInput
					id="signin-last-name"
					label="Last name"
					placeholder="Smith"
					autocomplete="family-name"
					bind:value={lastName}
					disabled={submitting}
					required
				/>
				<LabeledInput
					id="signin-member-id"
					label="Member ID"
					placeholder="e.g. 12"
					inputmode="numeric"
					autocomplete="off"
					spellcheck={false}
					inputClass="font-mono text-base"
					bind:value={memberIdValue}
					disabled={submitting}
					error={error ?? undefined}
					hint="The number you received when you created your account."
					required
				/>
				<Button type="submit" class="w-full" size="lg" disabled={submitting}>
					{#if submitting}
						<Spinner class="animate-spin" />
					{/if}
					Sign in
				</Button>
			</form>
		</Card.Content>
		<Card.Footer class="justify-center">
			<Button variant="link" href="/login/" class="text-sm">
				New to Sorrel? Enter an invitation code
			</Button>
		</Card.Footer>
	</Card.Root>
</div>
