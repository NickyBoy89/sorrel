<script lang="ts">
	import { mode, setMode, userPrefersMode } from "mode-watcher";
	import Check from "phosphor-svelte/lib/Check";
	import Monitor from "phosphor-svelte/lib/Monitor";
	import Moon from "phosphor-svelte/lib/Moon";
	import Sun from "phosphor-svelte/lib/Sun";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		class?: string;
	};

	let { class: className }: Props = $props();

	const isLight = $derived(userPrefersMode.current === "light");
	const isDark = $derived(userPrefersMode.current === "dark");
	const isSystem = $derived(userPrefersMode.current === "system");
	const ActiveIcon = $derived(
		mode.current === "dark" ? Moon : mode.current === "light" ? Sun : Monitor,
	);
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				variant="ghost"
				size="icon-sm"
				class={cn(className)}
				aria-label="Change theme"
				{...props}
			>
				<ActiveIcon />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end" class="min-w-36">
		<DropdownMenu.Label>Theme</DropdownMenu.Label>
		<DropdownMenu.Item
			onSelect={() => setMode("light")}
			data-active={isLight}
		>
			<Sun />
			Light
			{#if isLight}
				<Check class="ml-auto" />
			{/if}
		</DropdownMenu.Item>
		<DropdownMenu.Item
			onSelect={() => setMode("dark")}
			data-active={isDark}
		>
			<Moon />
			Dark
			{#if isDark}
				<Check class="ml-auto" />
			{/if}
		</DropdownMenu.Item>
		<DropdownMenu.Item
			onSelect={() => setMode("system")}
			data-active={isSystem}
		>
			<Monitor />
			System
			{#if isSystem}
				<Check class="ml-auto" />
			{/if}
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
