<script lang="ts">
	import type { HTMLInputAttributes } from "svelte/elements";
	import { Input } from "$lib/components/ui/input/index.js";
	import { Label } from "$lib/components/ui/label/index.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		id: string;
		label: string;
		value?: string;
		placeholder?: string;
		type?: "text" | "date" | "number" | "email" | "password" | "search" | "tel" | "url";
		name?: string;
		disabled?: boolean;
		required?: boolean;
		autocomplete?: HTMLInputAttributes["autocomplete"];
		inputmode?: HTMLInputAttributes["inputmode"];
		autocapitalize?: HTMLInputAttributes["autocapitalize"];
		spellcheck?: HTMLInputAttributes["spellcheck"];
		maxlength?: number;
		error?: string;
		hint?: string;
		class?: string;
		inputClass?: string;
	};

	let {
		id,
		label,
		value = $bindable(""),
		placeholder,
		type = "text",
		name,
		disabled = false,
		required = false,
		autocomplete,
		inputmode,
		autocapitalize,
		spellcheck,
		maxlength,
		error,
		hint,
		class: className,
		inputClass,
	}: Props = $props();
</script>

<div class={cn("flex flex-col gap-1.5", className)}>
	<Label for={id} class="text-foreground">{label}</Label>
	<Input
		{id}
		{name}
		{type}
		{placeholder}
		{disabled}
		{required}
		{autocomplete}
		{inputmode}
		{autocapitalize}
		{spellcheck}
		{maxlength}
		class={inputClass}
		bind:value
		aria-invalid={error ? true : undefined}
		aria-describedby={error ? `${id}-error` : hint ? `${id}-hint` : undefined}
	/>
	{#if error}
		<p id={`${id}-error`} class="text-destructive text-xs">{error}</p>
	{:else if hint}
		<p id={`${id}-hint`} class="text-muted-foreground text-xs">{hint}</p>
	{/if}
</div>
