import z from "zod"

export const UpdateGroceryItem = z.object({
  id: z.number(),
  quantity: z.string(),
  checked: z.boolean(),
})
export type UpdateGroceryItem = z.infer<typeof UpdateGroceryItem>;

export const GroceryItem = z.object({
  id: z.number(),
  name: z.string(),
  quantity: z.string(),
  category: z.optional(z.string()),
  checked: z.optional(z.boolean())
})
export type GroceryItem = z.infer<typeof GroceryItem>;

export const GroceryListId = z.number().brand<"GroceryListId">()
export type GroceryListId = z.infer<typeof GroceryListId>;

export const GroceryList = z.object({
  id: GroceryListId,
  name: z.optional(z.string())
})
export type GroceryList = z.infer<typeof GroceryList>;


export const Ingredient = z.object({
  id: z.number(),
  name: z.string(),
  category: z.optional(z.string())
})
export type Ingredient = z.infer<typeof Ingredient>;
