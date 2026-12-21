import z from "zod";
import { Menu, MenuItem } from "$lib/menu";
import { toDateInputValue } from "$lib/tools";
import { Api } from ".";

export class MenuApi extends Api {
	async findAll(): Promise<Array<Menu>> {
		return this.requestJson("/api/menu/list").then((data) => z.array(Menu).parse(data));
	}

	async find(menuId: number): Promise<Menu> {
		return this.requestJson(`/api/menu/${menuId}`).then((data) => Menu.parse(data));
	}

	async findItems(menuId: number): Promise<Array<MenuItem>> {
		return this.requestJson(`/api/menu/${menuId}/items`).then((data) =>
			z.array(MenuItem).parse(data),
		);
	}

	async create(name: string, date: Date): Promise<void> {
		await this.request("/api/menu/create", {
			method: "POST",
			body: new URLSearchParams({ name, date: toDateInputValue(date) }),
		});
	}

	async edit(menuId: number, name: string, date: Date): Promise<void> {
		await this.request(`/api/menu/${menuId}/edit`, {
			method: "POST",
			body: new URLSearchParams({ name, date: toDateInputValue(date) }),
		});
	}

	async createItem(menuId: number, name = "", description = ""): Promise<void> {
		await this.request(`/api/menu/${menuId}/create-item`, {
			method: "POST",
			body: new URLSearchParams({ name, description }),
		});
	}

	async editItem(
		itemId: number,
		input: { name: string; description: string; section: string },
	): Promise<void> {
		const params = new URLSearchParams({
			name: input.name,
			description: input.description,
			section: input.section,
		});
		await this.request(`/api/items/${itemId}/edit?${params}`, { method: "POST" });
	}

	async deleteItem(itemId: number): Promise<void> {
		await this.request(`/api/items/${itemId}/delete`, { method: "POST" });
	}

	async share(menuId: number, userIds: Array<number>): Promise<Record<string, boolean>> {
		return this.requestJson("/api/menu/share", {
			method: "POST",
			body: JSON.stringify({ menuId, users: userIds }),
		}).then((data) => z.record(z.string(), z.boolean()).parse(data));
	}
}
