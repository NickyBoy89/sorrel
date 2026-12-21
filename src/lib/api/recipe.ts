import { z } from "zod";
import { RecipeId, Recipe, CreateRecipeInput } from "$lib/recipe";
import { Api } from "./index";

export class Recipes extends Api {
	async find(recipeId: RecipeId): Promise<Recipe> {
		return this.requestJson(`/api/v1/recipes/${recipeId}`).then((data) => Recipe.parse(data));
	}

	async findAllIds(): Promise<Array<RecipeId>> {
		return this.requestJson("/api/v1/recipes").then((data) => z.array(RecipeId).parse(data));
	}

	async findAll(): Promise<Array<Recipe>> {
		const recipeIds = await this.findAllIds();
		return Promise.all(recipeIds.map((recipeId) => this.find(recipeId)));
	}

	async create(createRecipeInput: CreateRecipeInput): Promise<RecipeId> {
		return this.requestJson("/api/v1/recipes", {
			method: "POST",
			body: JSON.stringify(createRecipeInput),
		}).then((data) => RecipeId.parse(data));
	}

	async rename(recipeId: RecipeId, name: string): Promise<void> {
		await this.request(`/api/v1/recipes/${recipeId}`, {
			method: "PATCH",
			body: JSON.stringify({ name }),
		});
	}
}
