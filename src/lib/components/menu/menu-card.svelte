<script lang="ts">
	import { goto } from "$app/navigation";
	import DotsThreeVertical from "phosphor-svelte/lib/DotsThreeVertical";
	import PencilSimple from "phosphor-svelte/lib/PencilSimple";
	import ShareNetwork from "phosphor-svelte/lib/ShareNetwork";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { APIUrl } from "$lib/constants.js";
	import { MenuApi } from "$lib/api/menu.js";
	import { Button, buttonVariants } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import * as Dialog from "$lib/components/ui/dialog/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import type { Menu } from "$lib/menu.js";
	import { relativeMenuDate } from "$lib/menu.js";
	import { errorMessage, formatMenuDate, toDateInputValue, toJsDate } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";

	type Props = {
		menu: Menu;
		canEdit?: boolean;
		onchange?: () => void;
	};

	let { menu, canEdit = false, onchange }: Props = $props();

	const menuApi = new MenuApi(APIUrl);

	let editOpen = $state(false);
	let editName = $state("");
	let editDate = $state("");
	let saving = $state(false);

	const menuDate = $derived(toJsDate(menu.date));
	const relativeDate = $derived(relativeMenuDate(menuDate));
	const exactDate = $derived(formatMenuDate(menuDate));
	const href = $derived(canEdit ? `/edit-menu/?menu-id=${menu.id}` : `/menu/?menu-id=${menu.id}`);

	const openEdit = () => {
		editName = menu.name;
		editDate = toDateInputValue(menuDate);
		editOpen = true;
	};

	const handleSave = async (event: SubmitEvent) => {
		event.preventDefault();
		const name = editName.trim();
		if (saving || name.length === 0 || editDate.length === 0) return;
		saving = true;
		try {
			await menuApi.edit(menu.id, name, toJsDate(editDate));
			editOpen = false;
			toastSuccess("Menu updated");
			onchange?.();
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			saving = false;
		}
	};
</script>

<Card.Root class="relative">
	<Card.Header>
		<Card.Title class="text-base">
			<a href={href} class="after:absolute after:inset-0 focus-visible:outline-none">
				{menu.name}
			</a>
		</Card.Title>
		<Card.Description class="flex flex-wrap items-center gap-1.5">
			<span>{relativeDate}</span>
			<span aria-hidden="true">·</span>
			<span>{exactDate}</span>
		</Card.Description>
		{#if canEdit}
			<Card.Action class="relative z-10">
				<DropdownMenu.Root>
					<DropdownMenu.Trigger
						class={buttonVariants({ variant: "ghost", size: "icon-sm" })}
						aria-label={`Actions for ${menu.name}`}
					>
						<DotsThreeVertical />
					</DropdownMenu.Trigger>
					<DropdownMenu.Content align="end" class="min-w-44">
						<DropdownMenu.Item onSelect={openEdit}>
							<PencilSimple />
							Edit details
						</DropdownMenu.Item>
						<DropdownMenu.Item
							onSelect={() => goto(`/admin/share-menu/?menu-id=${menu.id}`)}
						>
							<ShareNetwork />
							Share with...
						</DropdownMenu.Item>
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			</Card.Action>
		{/if}
	</Card.Header>
</Card.Root>

<Dialog.Root bind:open={editOpen}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Edit menu details</Dialog.Title>
			<Dialog.Description>Update the menu name and the date it will be served.</Dialog.Description>
		</Dialog.Header>
		<form class="space-y-4" onsubmit={handleSave}>
			<LabeledInput
				id={`edit-menu-name-${menu.id}`}
				label="Name"
				bind:value={editName}
				disabled={saving}
			/>
			<LabeledInput
				id={`edit-menu-date-${menu.id}`}
				label="Date"
				type="date"
				bind:value={editDate}
				disabled={saving}
			/>
			<Dialog.Footer>
				<Button
					type="button"
					variant="outline"
					disabled={saving}
					onclick={() => (editOpen = false)}
				>
					Cancel
				</Button>
				<Button type="submit" disabled={saving || editName.trim().length === 0 || editDate.length === 0}>
					{#if saving}
						<Spinner class="animate-spin" />
					{/if}
					Save
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
