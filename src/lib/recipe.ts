import z from "zod";

import { APIUrl } from "./constants";

export const DEFAULT_RECIPE_COLOR = "#6b8f71";

export const RecipeId = z.int().positive().brand<"RecipeId">();
export type RecipeId = z.TypeOf<typeof RecipeId>;

export const RecipeIngredient = z.object({
	name: z.string(),
	quantity: z.string().default(""),
	notes: z.array(z.string()).default([]),
});
export type RecipeIngredient = z.TypeOf<typeof RecipeIngredient>;

export const RecipeStepSection = z.object({
	section: z.string(),
	steps: z.array(z.string()),
});
export type RecipeStepSection = z.TypeOf<typeof RecipeStepSection>;

export const RecipeContent = z.object({
	name: z.string(),
	description: z.string().default(""),
	active_time: z.string().default(""),
	total_time: z.string().default(""),
	image: z.string().nullable().default(null),
	ingredients: z.array(RecipeIngredient).default([]),
	steps: z.array(RecipeStepSection).default([]),
});
export type RecipeContent = z.TypeOf<typeof RecipeContent>;

export const Recipe = RecipeContent.extend({
	id: RecipeId,
});
export type Recipe = z.TypeOf<typeof Recipe>;

export const RecipeSummary = z.object({
	id: RecipeId,
	name: z.string(),
	description: z.string().default(""),
	active_time: z.string().default(""),
	total_time: z.string().default(""),
	image: z.string().nullable().default(null),
	ingredient_count: z.int().nonnegative(),
});
export type RecipeSummary = z.TypeOf<typeof RecipeSummary>;

export const RecipeImportPayload = z.union([RecipeContent, z.array(RecipeContent)]);
export type RecipeImportPayload = z.TypeOf<typeof RecipeImportPayload>;

export const CreateRecipeInput = RecipeContent;
export type CreateRecipeInput = RecipeContent;

export type RecipeEditorSubmission = {
	content: RecipeContent;
	pendingImage: File | null;
	imageRemoved: boolean;
};

const RECIPE_COLORS = [
	"#6b8f71",
	"#b27d5a",
	"#8d7aa8",
	"#c28f5a",
	"#4f8a9c",
	"#b5636b",
	"#7a8f4f",
	"#9b6b8f",
] as const;

const hashString = (value: string): number => {
	let hash = 2166136261;
	for (let index = 0; index < value.length; index += 1) {
		hash ^= value.charCodeAt(index);
		hash = Math.imul(hash, 16777619);
	}
	return hash >>> 0;
};

export const recipeColor = (name: string, description: string): string => {
	const hash = hashString(`${name.trim()}\n${description.trim()}`);
	return RECIPE_COLORS[hash % RECIPE_COLORS.length] ?? DEFAULT_RECIPE_COLOR;
};

export const recipeImageSrc = (
	recipe: Pick<Recipe | RecipeSummary, "id" | "image">,
): string | null => {
	if (!recipe.image) return null;
	if (/^(https?:|data:)/i.test(recipe.image)) return recipe.image;
	return `${APIUrl}/api/v1/recipes/${recipe.id}/image`;
};
