<script lang="ts">
	import { untrack } from "svelte";
	import DotsThreeVertical from "phosphor-svelte/lib/DotsThreeVertical";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import Trash from "phosphor-svelte/lib/Trash";
	import { buttonVariants } from "$lib/components/ui/button/index.js";
	import { Checkbox } from "$lib/components/ui/checkbox/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
	import type { GroceryItem } from "$lib/grocery_list.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError } from "$lib/toast.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		ingredient: GroceryItem;
		ondelete?: () => Promise<void> | void;
		showActions?: boolean;
	};

	let { ingredient, ondelete, showActions = true }: Props = $props();

	let checked = $state(untrack(() => ingredient.checked ?? false));
	let deleting = $state(false);

	const inputId = $derived(`grocery-item-${ingredient.id}`);

	const handleDelete = async () => {
		if (!ondelete || deleting) return;
		deleting = true;
		try {
			await ondelete();
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			deleting = false;
		}
	};
</script>

<div class="flex items-center gap-3 py-2">
	<Checkbox id={inputId} bind:checked aria-label={`Mark ${ingredient.name} complete`} />
	<label
		for={inputId}
		class={cn(
			"flex min-w-0 flex-1 cursor-pointer items-baseline gap-1.5 text-sm transition-colors",
			checked && "text-muted-foreground line-through",
		)}
	>
		{#if ingredient.quantity}
			<span class="shrink-0 text-xs text-muted-foreground">{ingredient.quantity}</span>
		{/if}
		<span class="truncate">{ingredient.name}</span>
	</label>
	{#if showActions && ondelete}
		<DropdownMenu.Root>
			<DropdownMenu.Trigger
				class={cn(buttonVariants({ variant: "ghost", size: "icon-sm" }))}
				aria-label={`Actions for ${ingredient.name}`}
			>
				{#if deleting}
					<Spinner class="animate-spin" />
				{:else}
					<DotsThreeVertical />
				{/if}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end">
				<DropdownMenu.Item variant="destructive" disabled={deleting} onSelect={handleDelete}>
					<Trash />
					Delete item
				</DropdownMenu.Item>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	{/if}
</div>
