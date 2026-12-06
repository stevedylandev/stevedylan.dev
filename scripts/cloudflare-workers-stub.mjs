// Dev-only stand-in for the `cloudflare:workers` module, aliased in
// astro.config.mjs when the Cloudflare adapter is skipped (see skipAdapter).
// It provides an in-memory fake KV so routes like /api/webmention can run
// under the plain Node/Vite dev server instead of 500ing on the import.
class MemoryKV {
	#store = new Map();

	async get(key) {
		return this.#store.get(key) ?? null;
	}

	async put(key, value) {
		this.#store.set(String(key), String(value));
	}

	async delete(key) {
		this.#store.delete(String(key));
	}

	async list({ prefix = "" } = {}) {
		return {
			keys: [...this.#store.keys()]
				.filter((key) => key.startsWith(prefix))
				.map((name) => ({ name })),
		};
	}
}

export const env = {
	WEBMENTIONS: new MemoryKV(),
};
