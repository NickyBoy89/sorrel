import z from "zod";
import { User } from "$lib/system";
import { Api } from ".";

export class UsersApi extends Api {
	async findAll(): Promise<Array<User>> {
		return this.requestJson("/api/users").then((data) => z.array(User).parse(data));
	}

	async find(userId: number): Promise<User> {
		const params = new URLSearchParams({ userId: `${userId}` });
		return this.requestJson(`/api/v1/user?${params}`).then((data) => User.parse(data));
	}
}
