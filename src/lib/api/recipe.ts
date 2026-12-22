import { z } from "zod";
import {
	RecipeId,
	Recipe,
	RecipeSummary,
	RecipeImportPayload,
	type RecipeContent,
} from "$lib/recipe";
import { Api } from "./index";

const jsonHeaders = (): Record<string, string> => ({
	"Content-Type": "application/json",
});

export class Recipes extends Api {
	async findAll(): Promise<Array<RecipeSummary>> {
		return this.requestJson("/api/v1/recipes").then((data) =>
			z.array(RecipeSummary).parse(data),
		);
	}

	async find(recipeId: RecipeId): Promise<Recipe> {
		return this.requestJson(`/api/v1/recipes/${recipeId}`).then((data) =>
			Recipe.parse(data),
		);
	}

	async create(input: RecipeContent): Promise<Recipe> {
		return this.requestJson("/api/v1/recipes", {
			method: "POST",
			headers: jsonHeaders(),
			body: JSON.stringify(input),
		}).then((data) => Recipe.parse(data));
	}

	async update(recipeId: RecipeId, input: RecipeContent): Promise<Recipe> {
		return this.requestJson(`/api/v1/recipes/${recipeId}`, {
			method: "PUT",
			headers: jsonHeaders(),
			body: JSON.stringify(input),
		}).then((data) => Recipe.parse(data));
	}

	async delete(recipeId: RecipeId): Promise<void> {
		await this.request(`/api/v1/recipes/${recipeId}`, { method: "DELETE" });
	}

	async uploadImage(recipeId: RecipeId, file: File): Promise<Recipe> {
		const form = new FormData();
		form.append("image", file);
		return this.requestJson(`/api/v1/recipes/${recipeId}/image`, {
			method: "POST",
			body: form,
		}).then((data) => Recipe.parse(data));
	}

	async deleteImage(recipeId: RecipeId): Promise<void> {
		await this.request(`/api/v1/recipes/${recipeId}/image`, { method: "DELETE" });
	}

	async exportJson(recipeId: RecipeId): Promise<string> {
		return this.requestText(`/api/v1/recipes/${recipeId}/export`);
	}

	async exportAllJson(): Promise<string> {
		return this.requestText("/api/v1/recipes/export");
	}

	async exportPdf(recipeId: RecipeId): Promise<Blob> {
		const response = await this.request(`/api/v1/recipes/${recipeId}/pdf`, {
			headers: { Accept: "application/pdf" },
		});
		return response.blob();
	}

	async import(payload: RecipeImportPayload): Promise<Array<RecipeSummary>> {
		return this.requestJson("/api/v1/recipes/import", {
			method: "POST",
			headers: jsonHeaders(),
			body: JSON.stringify(payload),
		}).then((data) => z.array(RecipeSummary).parse(data));
	}
}
