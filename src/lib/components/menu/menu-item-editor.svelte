<script lang="ts">
	import { untrack } from "svelte";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import Trash from "phosphor-svelte/lib/Trash";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import * as Select from "$lib/components/ui/select/index.js";
	import ConfirmDialog from "$lib/components/feedback/confirm-dialog.svelte";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import LabeledTextarea from "$lib/components/forms/labeled-textarea.svelte";
	import type { MenuItem } from "$lib/menu.js";
	import { menuSections } from "$lib/menu.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	type Props = {
		item: MenuItem;
		onchange: () => void;
	};

	let { item, onchange }: Props = $props();

	const menuApi = new MenuApi(APIUrl);

	let name = $state(untrack(() => item.name));
	let description = $state(untrack(() => item.description));
	let section = $state(untrack(() => item.section ?? "mains"));
	let saving = $state(false);
	let deleteOpen = $state(false);

	const sectionOptions = $derived(
		menuSections.includes(section as (typeof menuSections)[number])
			? [...menuSections]
			: [...menuSections, section],
	);
	const dirty = $derived(
		name !== item.name ||
			description !== item.description ||
			section !== (item.section ?? "mains"),
	);
	const labelForSection = (value: string): string =>
		value.length > 0 ? value.charAt(0).toUpperCase() + value.slice(1) : value;

	const handleSubmit = async (event: SubmitEvent) => {
		event.preventDefault();
		if (saving || !dirty) return;
		saving = true;
		try {
			await menuApi.editItem(item.id, { name, description, section });
			toastSuccess("Menu item saved");
			onchange();
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			saving = false;
		}
	};

	const handleDelete = async () => {
		await menuApi.deleteItem(item.id);
		toastSuccess("Menu item deleted");
		onchange();
	};
</script>

<Card.Root>
	<form onsubmit={handleSubmit}>
		<Card.Header>
			<Card.Title class="text-sm">Menu item</Card.Title>
			<Card.Description>
				{#if dirty}
					You have unsaved changes.
				{:else}
					Changes appear in the preview as soon as you save.
				{/if}
			</Card.Description>
		</Card.Header>
		<Card.Content class="mt-3 space-y-3">
			<LabeledInput
				id={`menu-item-name-${item.id}`}
				label="Name"
				placeholder="Name of dish..."
				bind:value={name}
				disabled={saving}
			/>
			<LabeledTextarea
				id={`menu-item-description-${item.id}`}
				label="Description"
				placeholder="Description (optional)"
				bind:value={description}
				disabled={saving}
			/>
			<div class="flex flex-col gap-1.5">
				<Label for={`menu-item-section-${item.id}`}>Section</Label>
				<Select.Root type="single" bind:value={section}>
					<Select.Trigger id={`menu-item-section-${item.id}`} class="w-full" disabled={saving}>
						<Select.Value placeholder="Section" />
					</Select.Trigger>
					<Select.Content>
						{#each sectionOptions as option (option)}
							<Select.Item value={option} label={labelForSection(option)}>
								{labelForSection(option)}
							</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
			</div>
		</Card.Content>
		<Card.Footer class="mt-3 justify-between gap-2">
			<Button
				type="button"
				variant="destructive"
				size="sm"
				disabled={saving}
				onclick={() => (deleteOpen = true)}
			>
				<Trash />
				Delete
			</Button>
			<Button type="submit" size="sm" disabled={saving || !dirty}>
				{#if saving}
					<Spinner class="animate-spin" />
				{/if}
				Save
			</Button>
		</Card.Footer>
	</form>
</Card.Root>

<ConfirmDialog
	bind:open={deleteOpen}
	title="Delete menu item?"
	description={`"${item.name || "This item"}" will be removed from the menu.`}
	confirmLabel="Delete item"
	onconfirm={handleDelete}
/>
