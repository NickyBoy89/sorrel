<script lang="ts">
	import Spinner from "phosphor-svelte/lib/Spinner";
	import * as AlertDialog from "$lib/components/ui/alert-dialog/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError } from "$lib/toast.js";

	type Props = {
		open?: boolean;
		title: string;
		description: string;
		confirmLabel?: string;
		cancelLabel?: string;
		destructive?: boolean;
		onconfirm: () => void | Promise<void>;
	};

	let {
		open = $bindable(false),
		title,
		description,
		confirmLabel = "Confirm",
		cancelLabel = "Cancel",
		destructive = true,
		onconfirm,
	}: Props = $props();

	let pending = $state(false);

	const handleConfirm = async () => {
		if (pending) return;
		pending = true;
		try {
			await onconfirm();
			open = false;
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			pending = false;
		}
	};
</script>

<AlertDialog.Root bind:open>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>{title}</AlertDialog.Title>
			<AlertDialog.Description>{description}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={pending}>{cancelLabel}</AlertDialog.Cancel>
			<Button
				variant={destructive ? "destructive" : "default"}
				disabled={pending}
				onclick={handleConfirm}
			>
				{#if pending}
					<Spinner class="animate-spin" />
				{/if}
				{confirmLabel}
			</Button>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
