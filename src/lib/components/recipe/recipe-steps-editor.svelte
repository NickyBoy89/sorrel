<script lang="ts">
	import Plus from "phosphor-svelte/lib/Plus";
	import Trash from "phosphor-svelte/lib/Trash";
	import X from "phosphor-svelte/lib/X";
	import LabeledInput from "$lib/components/forms/labeled-input.svelte";
	import LabeledTextarea from "$lib/components/forms/labeled-textarea.svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import type { RecipeStepSection } from "$lib/recipe.js";

	type Props = {
		steps?: Array<RecipeStepSection>;
		disabled?: boolean;
		idPrefix?: string;
	};

	let {
		steps = $bindable([]),
		disabled = false,
		idPrefix = "recipe-step",
	}: Props = $props();

	const addSection = () => {
		steps = [...steps, { section: "", steps: [""] }];
	};

	const removeSection = (sectionIndex: number) => {
		steps = steps.filter((_, index) => index !== sectionIndex);
	};

	const addStep = (sectionIndex: number) => {
		steps = steps.map((section, index) =>
			index === sectionIndex ? { ...section, steps: [...section.steps, ""] } : section,
		);
	};

	const removeStep = (sectionIndex: number, stepIndex: number) => {
		steps = steps.map((section, index) =>
			index === sectionIndex
				? { ...section, steps: section.steps.filter((_, itemIndex) => itemIndex !== stepIndex) }
				: section,
		);
	};
</script>

<div class="space-y-3">
	{#if steps.length === 0}
		<p class="text-muted-foreground text-xs">
			No steps yet. Add a section to start writing the method.
		</p>
	{/if}

	{#each steps as section, sectionIndex (sectionIndex)}
		<div class="space-y-3 border p-3">
			<div class="flex items-end gap-2">
				<div class="min-w-0 flex-1">
					<LabeledInput
						id={`${idPrefix}-${sectionIndex}-section`}
						label="Section"
						placeholder="e.g. Cake assembly"
						bind:value={section.section}
						{disabled}
					/>
				</div>
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					aria-label="Remove section"
					onclick={() => removeSection(sectionIndex)}
					{disabled}
				>
					<Trash />
				</Button>
			</div>

			<div class="space-y-2">
				{#each section.steps as _, stepIndex (stepIndex)}
					<div class="flex items-start gap-2">
						<div class="min-w-0 flex-1">
							<LabeledTextarea
								id={`${idPrefix}-${sectionIndex}-step-${stepIndex}`}
								label={`Step ${stepIndex + 1}`}
								rows={2}
								placeholder="Describe this step"
								bind:value={section.steps[stepIndex]}
								{disabled}
							/>
						</div>
						<Button
							type="button"
							variant="ghost"
							size="icon-sm"
							class="mt-6"
							aria-label={`Remove step ${stepIndex + 1}`}
							onclick={() => removeStep(sectionIndex, stepIndex)}
							{disabled}
						>
							<X />
						</Button>
					</div>
				{/each}
			</div>

			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={() => addStep(sectionIndex)}
				{disabled}
			>
				<Plus />
				Add step
			</Button>
		</div>
	{/each}

	<Button type="button" variant="outline" size="sm" onclick={addSection} {disabled}>
		<Plus />
		Add section
	</Button>
</div>
