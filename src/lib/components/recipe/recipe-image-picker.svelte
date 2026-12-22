<script lang="ts">
	import Image from "phosphor-svelte/lib/Image";
	import Trash from "phosphor-svelte/lib/Trash";
	import UploadSimple from "phosphor-svelte/lib/UploadSimple";
	import { Button } from "$lib/components/ui/button/index.js";

	type Props = {
		src: string | null;
		alt: string;
		disabled?: boolean;
		onfile: (file: File) => void;
		onremove: () => void;
	};

	let { src, alt, disabled = false, onfile, onremove }: Props = $props();

	let fileInput: HTMLInputElement | undefined = $state();

	const handleFileChange = (event: Event) => {
		if (!(event.currentTarget instanceof HTMLInputElement)) return;
		const file = event.currentTarget.files?.[0];
		if (file) {
			onfile(file);
		}
		event.currentTarget.value = "";
	};
</script>

<div class="space-y-3">
	<div class="bg-muted relative aspect-[4/3] w-full overflow-hidden border">
		{#if src}
			<img {src} {alt} class="h-full w-full object-cover" />
		{:else}
			<div class="text-muted-foreground flex h-full w-full flex-col items-center justify-center gap-2">
				<Image class="size-10" aria-hidden="true" />
				<span class="text-xs">No image yet</span>
			</div>
		{/if}
	</div>

	<input
		bind:this={fileInput}
		class="sr-only"
		type="file"
		accept="image/jpeg,image/png,image/gif,image/webp"
		onchange={handleFileChange}
		{disabled}
	/>
	<div class="flex flex-wrap gap-2">
		<Button
			type="button"
			variant="outline"
			size="sm"
			onclick={() => fileInput?.click()}
			{disabled}
		>
			<UploadSimple />
			{src ? "Replace image" : "Choose image"}
		</Button>
		{#if src}
			<Button type="button" variant="ghost" size="sm" onclick={onremove} {disabled}>
				<Trash />
				Remove
			</Button>
		{/if}
	</div>
	<p class="text-muted-foreground text-xs">
		JPEG, PNG, GIF or WebP, up to 10 MB. Cards crop the image to a 4:3 frame.
	</p>
</div>
