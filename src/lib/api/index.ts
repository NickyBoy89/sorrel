import { getSessionToken } from "$lib/session";

export class ApiError extends Error {
	readonly status: number;

	constructor(message: string, status: number) {
		super(message);
		this.name = "ApiError";
		this.status = status;
	}
}

export class Api {
	readonly url: string;

	constructor(url: string) {
		this.url = url;
	}

	async request(path: string, init?: RequestInit): Promise<Response> {
		const headers = new Headers(init?.headers);
		const token = getSessionToken();
		if (token && !headers.has("Authorization")) {
			headers.set("Authorization", `Bearer ${token}`);
		}

		const response = await fetch(`${this.url}${path}`, {
			...init,
			headers,
		});
		if (!response.ok) {
			const body = await response.text().catch(() => "");
			throw new ApiError(
				body.trim() || response.statusText || `Request failed (${response.status})`,
				response.status,
			);
		}
		return response;
	}

	async requestJson(path: string, init?: RequestInit): Promise<unknown> {
		const response = await this.request(path, init);
		return response.json();
	}

	async requestText(path: string, init?: RequestInit): Promise<string> {
		const response = await this.request(path, init);
		return response.text();
	}
}
