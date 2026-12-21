import z from "zod";
import { GroceryItem } from "./grocery_list";

export const DEFAULT_RECIPE_COLOR = "#f1e4cd";

export const RecipeId = z.int().brand<"RecipeId">()
export type RecipeId = z.TypeOf<typeof RecipeId>;

export const Recipe = z.object({
  id: RecipeId,
  name: z.string(),
  color: z.string(),
  ingredients: z.array(GroceryItem),
});
export type Recipe = z.TypeOf<typeof Recipe>;

export const CreateRecipeInput = z.object({
  name: z.string(),
  color: z.string(),
  ingredient_ids: z.array(z.number()).default([]),
});
export type CreateRecipeInput = z.TypeOf<typeof CreateRecipeInput>;
