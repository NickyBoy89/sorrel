<script lang="ts">
	import { Separator } from "$lib/components/ui/separator/index.js";
	import type { MenuItem } from "$lib/menu.js";
	import { formatMenuDate } from "$lib/tools.js";
	import { cn } from "$lib/utils.js";

	type Props = {
		name: string;
		date: Date;
		sections: Map<string, Array<MenuItem>>;
		class?: string;
	};

	let { name, date, sections, class: className }: Props = $props();
</script>

<article
	class={cn(
		"bg-card text-card-foreground font-serif mx-auto w-full max-w-2xl border px-6 py-10 text-center shadow-xs print:border-0 print:bg-white print:text-black print:shadow-none md:px-10 md:py-14",
		className,
	)}
>
	<header class="mb-10 space-y-2">
		<h1 class="text-4xl leading-tight sm:text-5xl">{name}</h1>
		<p class="text-lg sm:text-xl">{formatMenuDate(date)}</p>
	</header>

	<div class="space-y-10">
		{#each [...sections] as [sectionName, items] (sectionName)}
			<section class="space-y-4">
				<h2 class="text-3xl sm:text-4xl">{sectionName}</h2>
				<Separator class="mx-auto w-16" />
				<ul class="space-y-4">
					{#each items as item (item.id)}
						<li class="space-y-1">
							<p class="text-2xl leading-snug sm:text-3xl">{item.name}</p>
							{#if item.description}
								<p class="text-muted-foreground text-lg italic sm:text-xl print:text-black">
									{item.description}
								</p>
							{/if}
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</div>
</article>
