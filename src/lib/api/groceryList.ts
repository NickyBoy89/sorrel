import z from "zod";
import {
	GroceryList,
	GroceryItem,
	Ingredient,
	UpdateGroceryItem,
} from "$lib/grocery_list";
import { Api } from ".";

export class GroceryListApi extends Api {
	async findAll(): Promise<Array<GroceryList>> {
		return this.requestJson("/api/v1/grocery_list").then((data) => z.array(GroceryList).parse(data));
	}

	async findItems(groceryListId: number): Promise<Array<GroceryItem>> {
		return this.requestJson(`/api/v1/grocery_list/${groceryListId}`).then((data) =>
			z.array(GroceryItem).parse(data),
		);
	}

	async create(): Promise<number> {
		const body = await this.requestText("/api/v1/grocery_list", { method: "POST" });
		const id = Number.parseInt(body);
		if (Number.isNaN(id)) {
			throw new Error("The server returned an invalid grocery list id.");
		}
		return id;
	}

	async rename(groceryListId: number, name: string): Promise<void> {
		await this.request(`/api/v1/grocery_list/${groceryListId}`, {
			method: "PUT",
			body: JSON.stringify({ id: groceryListId, name }),
		});
	}

	async deleteList(groceryListId: number): Promise<void> {
		await this.request(`/api/v1/grocery_list/${groceryListId}`, { method: "DELETE" });
	}

	async addItem(groceryListId: number, ingredientId: number, quantity: string): Promise<void> {
		await this.request(`/api/v1/grocery_list/${groceryListId}`, {
			method: "POST",
			body: JSON.stringify({ id: ingredientId, quantity, checked: false }),
		});
	}

	async deleteItem(groceryListId: number, itemId: number): Promise<void> {
		await this.request(`/api/v1/grocery_list/${groceryListId}/item/${itemId}`, {
			method: "DELETE",
		});
	}

	async share(groceryListId: number, userIds: Array<number>): Promise<Record<string, boolean>> {
		return this.requestJson(`/api/v1/grocery_list/${groceryListId}/share`, {
			method: "POST",
			body: JSON.stringify(userIds),
		}).then((data) => z.record(z.string(), z.boolean()).parse(data));
	}

	async update(groceryListId: number, data: Array<UpdateGroceryItem>): Promise<Response> {
		return this.request(`/api/v1/grocery_list/${groceryListId}`, {
			method: "PATCH",
			body: JSON.stringify(data),
		});
	}

	async findIngredients(): Promise<Array<Ingredient>> {
		return this.requestJson("/api/v1/ingredients").then((data) =>
			z.array(Ingredient).parse(data),
		);
	}

	async createIngredient(name: string): Promise<Ingredient> {
		const body = await this.requestText("/api/v1/ingredients", {
			method: "POST",
			body: JSON.stringify({ name }),
		});
		const id = Number.parseInt(body);
		if (Number.isNaN(id)) {
			throw new Error("The server returned an invalid ingredient id.");
		}
		return { id, name };
	}
}
