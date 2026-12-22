<script lang="ts">
	import { Label } from "$lib/components/ui/label/index.js";
	import { Textarea } from "$lib/components/ui/textarea/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		id: string;
		label: string;
		value?: string;
		placeholder?: string;
		name?: string;
		rows?: number;
		disabled?: boolean;
		error?: string;
		class?: string;
	};

	let {
		id,
		label,
		value = $bindable(""),
		placeholder,
		name,
		rows = 3,
		disabled = false,
		error,
		class: className,
	}: Props = $props();
</script>

<div class={cn("flex flex-col gap-1.5", className)}>
	<Label for={id} class="text-foreground">{label}</Label>
	<Textarea
		{id}
		{name}
		{placeholder}
		{rows}
		{disabled}
		bind:value
		aria-invalid={error ? true : undefined}
		aria-describedby={error ? `${id}-error` : undefined}
	/>
	{#if error}
		<p id={`${id}-error`} class="text-xs text-destructive">{error}</p>
	{/if}
</div>
