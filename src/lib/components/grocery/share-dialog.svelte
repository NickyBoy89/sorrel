<script lang="ts">
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { Button } from "$lib/components/ui/button/index.js";
	import { Checkbox } from "$lib/components/ui/checkbox/index.js";
	import * as Dialog from "$lib/components/ui/dialog/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import ErrorAlert from "$lib/components/feedback/error-alert.svelte";
	import LoadingState from "$lib/components/feedback/loading-state.svelte";
	import EmptyState from "$lib/components/feedback/empty-state.svelte";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";

	type Props = {
		open?: boolean;
		title?: string;
		description?: string;
		users: Array<User>;
		loading?: boolean;
		onshare: (userIds: Array<number>) => Promise<void> | void;
	};

	let {
		open = $bindable(false),
		title = "Share list",
		description = "Choose who should be able to see this grocery list.",
		users,
		loading = false,
		onshare,
	}: Props = $props();

	let selected = $state<Array<number>>([]);
	let submitting = $state(false);
	let error = $state<string | null>(null);

	$effect(() => {
		if (open) {
			selected = [];
			error = null;
		}
	});

	const toggleUser = (userId: number, checked: boolean) => {
		if (checked) {
			if (!selected.includes(userId)) {
				selected = [...selected, userId];
			}
		} else {
			selected = selected.filter((id) => id !== userId);
		}
	};

	const handleShare = async () => {
		if (submitting || selected.length === 0) return;
		submitting = true;
		error = null;
		try {
			await onshare(selected);
			open = false;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	};
</script>

<Dialog.Root bind:open>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			<Dialog.Description>{description}</Dialog.Description>
		</Dialog.Header>

		{#if error}
			<ErrorAlert message={error} title="Could not share" />
		{/if}

		{#if loading}
			<LoadingState rows={3} />
		{:else if users.length === 0}
			<EmptyState title="No users found" description="There are no other accounts to share with." />
		{:else}
			<ul class="max-h-64 space-y-1 overflow-y-auto">
				{#each users as user (user.id)}
					<li class="hover:bg-muted flex items-center gap-2 px-1 py-1.5">
						<Checkbox
							id={`share-user-${user.id}`}
							checked={selected.includes(user.id)}
							onCheckedChange={(checked) => toggleUser(user.id, checked)}
						/>
						<Label for={`share-user-${user.id}`} class="flex-1 cursor-pointer">
							{user.display_name}
						</Label>
					</li>
				{/each}
			</ul>
		{/if}

		<Dialog.Footer>
			<Button variant="outline" onclick={() => (open = false)} disabled={submitting}>
				Cancel
			</Button>
			<Button onclick={handleShare} disabled={selected.length === 0 || submitting || loading}>
				{#if submitting}
					<Spinner class="animate-spin" />
				{/if}
				Share
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
