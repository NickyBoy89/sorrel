<script lang="ts">
	import CaretDown from "phosphor-svelte/lib/CaretDown";
	import Check from "phosphor-svelte/lib/Check";
	import Plus from "phosphor-svelte/lib/Plus";
	import Spinner from "phosphor-svelte/lib/Spinner";
	import { buttonVariants } from "$lib/components/ui/button/index.js";
	import * as Command from "$lib/components/ui/command/index.js";
	import * as Popover from "$lib/components/ui/popover/index.js";
	import type { Ingredient } from "$lib/grocery_list.js";
	import { errorMessage } from "$lib/tools.js";
	import { toastError } from "$lib/toast.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		id?: string;
		ingredients: Array<Ingredient>;
		value?: number | null;
		onchange?: (ingredient: Ingredient | null) => void;
		oncreate?: (name: string) => Promise<Ingredient | null>;
		placeholder?: string;
		disabled?: boolean;
		class?: string;
	};

	let {
		id,
		ingredients,
		value = $bindable(null),
		onchange,
		oncreate,
		placeholder = "Select an ingredient",
		disabled = false,
		class: className,
	}: Props = $props();

	let open = $state(false);
	let search = $state("");
	let creating = $state(false);

	$effect(() => {
		if (!open) {
			search = "";
			creating = false;
		}
	});

	const selected = $derived(
		value === null ? null : (ingredients.find((ingredient) => ingredient.id === value) ?? null),
	);
	const trimmedSearch = $derived(search.trim());
	const matchingIngredient = $derived(
		ingredients.find(
			(ingredient) => ingredient.name.toLowerCase() === trimmedSearch.toLowerCase(),
		),
	);
	const canCreate = $derived(
		trimmedSearch.length > 0 && matchingIngredient === undefined && oncreate !== undefined,
	);

	const handleSelect = (ingredient: Ingredient) => {
		value = ingredient.id;
		onchange?.(ingredient);
		open = false;
	};

	const handleCreate = async () => {
		if (!oncreate || !canCreate || creating) return;
		creating = true;
		try {
			const created = await oncreate(trimmedSearch);
			if (created) {
				handleSelect(created);
			}
		} catch (error) {
			toastError(errorMessage(error));
		} finally {
			creating = false;
		}
	};
</script>

<Popover.Root bind:open>
	<Popover.Trigger
		{id}
		class={cn(
			buttonVariants({ variant: "outline" }),
			"w-full justify-between font-normal",
			className,
		)}
		{disabled}
	>
		<span class={cn("truncate", selected === null && "text-muted-foreground")}>
			{selected?.name ?? placeholder}
		</span>
		<CaretDown class="text-muted-foreground size-4 shrink-0" />
	</Popover.Trigger>
	<Popover.Content class="p-0" align="start">
		<Command.Root onStateChange={(state) => (search = state.search)}>
			<Command.Input placeholder="Search ingredients..." />
			<Command.List>
				<Command.Empty>No ingredients found.</Command.Empty>
				{#if canCreate}
					<Command.Group>
						<Command.Item value={trimmedSearch} onSelect={handleCreate} disabled={creating}>
							{#if creating}
								<Spinner class="animate-spin" />
							{:else}
								<Plus />
							{/if}
							Create "{trimmedSearch}"
						</Command.Item>
					</Command.Group>
				{/if}
				<Command.Group>
					{#each ingredients as ingredient (ingredient.id)}
						<Command.Item value={ingredient.name} onSelect={() => handleSelect(ingredient)}>
							<span>{ingredient.name}</span>
							{#if value === ingredient.id}
								<Check class="ml-auto" />
							{/if}
						</Command.Item>
					{/each}
				</Command.Group>
			</Command.List>
		</Command.Root>
	</Popover.Content>
</Popover.Root>
