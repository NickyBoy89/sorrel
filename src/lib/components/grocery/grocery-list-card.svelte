<script lang="ts">
	import { onMount, untrack } from "svelte";
	import DotsThreeVertical from "phosphor-svelte/lib/DotsThreeVertical";
	import PencilSimple from "phosphor-svelte/lib/PencilSimple";
	import ShareNetwork from "phosphor-svelte/lib/ShareNetwork";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import Trash from "phosphor-svelte/lib/Trash";
	import { APIUrl } from "$lib/constants.js";
	import { GroceryListApi } from "$lib/api/groceryList.js";
	import { UsersApi } from "$lib/api/users.js";
	import { Badge } from "$lib/components/ui/badge/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as Card from "$lib/components/ui/card/index.js";
	import * as Dialog from "$lib/components/ui/dialog/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
	import { Skeleton } from "$lib/components/ui/skeleton/index.js";
	import { buttonVariants } from "$lib/components/ui/button/index.js";
	import ConfirmDialog from "$lib/components/feedback/confirm-dialog.svelte";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import type { GroceryList } from "$lib/grocery_list.js";
	import type { User } from "$lib/system.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError, toastSuccess } from "$lib/toast.js";
	import ShareDialog from "./share-dialog.svelte";

	type Props = {
		list: GroceryList;
		onchange?: () => void;
		initialCount?: number;
	};

	let { list, onchange, initialCount }: Props = $props();

	const groceryApi = new GroceryListApi(APIUrl);
	const usersApi = new UsersApi(APIUrl);

	let itemCount = $state<number | null>(untrack(() => initialCount ?? null));
	let countError = $state<string | null>(null);
	let renameOpen = $state(false);
	let renameValue = $state("");
	let savingName = $state(false);
	let deleteOpen = $state(false);
	let shareOpen = $state(false);
	let users = $state<Array<User>>([]);
	let usersLoading = $state(false);

	const displayName = $derived(list.name?.trim() || "Untitled list");

	const loadCount = async () => {
		countError = null;
		try {
			const items = await groceryApi.findItems(list.id);
			itemCount = items.length;
		} catch (error) {
			countError = errorMessage(error);
		}
	};

	onMount(() => {
		if (initialCount === undefined) {
			void loadCount();
		}
	});

	const openRename = () => {
		renameValue = list.name ?? "";
		renameOpen = true;
	};

	const handleRename = async (event: SubmitEvent) => {
		event.preventDefault();
		const name = renameValue.trim();
		if (savingName || name.length === 0) return;
		savingName = true;
		try {
			await groceryApi.rename(list.id, name);
			renameOpen = false;
			toastSuccess("List renamed");
			onchange?.();
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			savingName = false;
		}
	};

	const handleDelete = async () => {
		await groceryApi.deleteList(list.id);
		toastSuccess("List deleted");
		onchange?.();
	};

	const openShare = async () => {
		shareOpen = true;
		if (users.length > 0) return;
		usersLoading = true;
		try {
			users = await usersApi.findAll();
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			usersLoading = false;
		}
	};

	const handleShare = async (userIds: Array<number>) => {
		await groceryApi.share(list.id, userIds);
		toastSuccess("List shared");
	};
</script>

<Card.Root class="relative">
	<Card.Header>
		<Card.Title class="text-base">
			<a
				href={`/grocery_lists/list/?id=${list.id}`}
				class="after:absolute after:inset-0 focus-visible:outline-none"
			>
				{displayName}
			</a>
		</Card.Title>
		<Card.Description class="flex items-center gap-2">
			{#if itemCount !== null}
				<Badge variant="secondary">
					{itemCount} {itemCount === 1 ? "item" : "items"}
				</Badge>
			{:else if countError === null}
				<Skeleton class="h-5 w-14" />
			{/if}
			{#if countError}
				<span class="text-destructive">{countError}</span>
			{/if}
		</Card.Description>
		<Card.Action class="relative z-10">
			<DropdownMenu.Root>
				<DropdownMenu.Trigger
					class={buttonVariants({ variant: "ghost", size: "icon-sm" })}
					aria-label={`Actions for ${displayName}`}
				>
					<DotsThreeVertical />
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end" class="min-w-40">
					<DropdownMenu.Item onSelect={openRename}>
						<PencilSimple />
						Rename
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={openShare}>
						<ShareNetwork />
						Share
					</DropdownMenu.Item>
					<DropdownMenu.Separator />
					<DropdownMenu.Item variant="destructive" onSelect={() => (deleteOpen = true)}>
						<Trash />
						Delete
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</Card.Action>
	</Card.Header>
</Card.Root>

<Dialog.Root bind:open={renameOpen}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Rename list</Dialog.Title>
			<Dialog.Description>Give this grocery list a recognizable name.</Dialog.Description>
		</Dialog.Header>
		<form class="space-y-4" onsubmit={handleRename}>
			<LabeledInput
				id={`rename-list-${list.id}`}
				label="List name"
				placeholder="e.g. Weekly shop"
				bind:value={renameValue}
				disabled={savingName}
			/>
			<Dialog.Footer>
				<Button
					type="button"
					variant="outline"
					disabled={savingName}
					onclick={() => (renameOpen = false)}
				>
					Cancel
				</Button>
				<Button type="submit" disabled={savingName || renameValue.trim().length === 0}>
					{#if savingName}
						<Spinner class="animate-spin" />
					{/if}
					Save
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<ConfirmDialog
	bind:open={deleteOpen}
	title="Delete grocery list?"
	description={`"${displayName}" and all of its items will be permanently deleted.`}
	confirmLabel="Delete list"
	onconfirm={handleDelete}
/>

<ShareDialog
	bind:open={shareOpen}
	title={`Share ${displayName}`}
	users={users}
	loading={usersLoading}
	onshare={handleShare}
/>
