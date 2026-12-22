<script lang="ts">
	import Spinner from "phosphor-svelte/lib/Spinner";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import { Checkbox } from "$lib/components/ui/checkbox/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import type { MemberDetails } from "$lib/system.js";

	type Props = {
		submitting?: boolean;
		submitLabel?: string;
		error?: string | null;
		onsubmit: (details: MemberDetails) => Promise<void> | void;
	};

	let {
		submitting = false,
		submitLabel = "Continue",
		error = null,
		onsubmit,
	}: Props = $props();

	let firstName = $state("");
	let lastName = $state("");
	let consent = $state(false);
	let validationError = $state<string | null>(null);

	const displayError = $derived(validationError ?? error);

	const handleSubmit = async (event: SubmitEvent) => {
		event.preventDefault();
		if (submitting) return;

		const trimmedFirst = firstName.trim();
		const trimmedLast = lastName.trim();

		if (trimmedFirst.length === 0) {
			validationError = "Enter a first name.";
			return;
		}
		if (trimmedLast.length === 0) {
			validationError = "Enter a last name.";
			return;
		}
		if (!consent) {
			validationError = "Please agree to the permissions to continue.";
			return;
		}

		validationError = null;
		await onsubmit({
			first_name: trimmedFirst,
			last_name: trimmedLast,
			consent,
		});
	};
</script>

<form class="space-y-5" onsubmit={handleSubmit}>
	{#if displayError}
		<ErrorAlert message={displayError} title="Please check the form" />
	{/if}

	<div class="grid gap-4 sm:grid-cols-2">
		<LabeledInput
			id="first-name"
			label="First name"
			placeholder="Jane"
			autocomplete="given-name"
			bind:value={firstName}
			disabled={submitting}
			required
		/>
		<LabeledInput
			id="last-name"
			label="Last name"
			placeholder="Smith"
			autocomplete="family-name"
			bind:value={lastName}
			disabled={submitting}
			required
		/>
	</div>

	<div class="bg-muted/40 flex items-start gap-3 rounded-none border p-3">
		<Checkbox id="consent" bind:checked={consent} disabled={submitting} />
		<Label for="consent" class="cursor-pointer text-sm leading-snug font-normal">
			I agree that Sorrel may store my name and use it to share menus and grocery lists with me.
		</Label>
	</div>

	<Button type="submit" class="w-full" size="lg" disabled={submitting}>
		{#if submitting}
			<Spinner class="animate-spin" />
		{/if}
		{submitLabel}
	</Button>
</form>
