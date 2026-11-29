import { describeError } from "./errors.js";

export class EventBus {
    constructor() {
        this.handlers = new Map();
        this.errors = [];
    }

    on(type, handler) {
        const list = this.handlers.get(type) ?? [];
        list.push(handler);
        this.handlers.set(type, list);
        return () => {
            const current = this.handlers.get(type) ?? [];
            this.handlers.set(
                type,
                current.filter((h) => h !== handler),
            );
        };
    }

    once(type, handler) {
        const off = this.on(type, (event) => {
            off();
            return handler(event);
        });
        return off;
    }

    listenerCount(type) {
        return (this.handlers.get(type) ?? []).length;
    }

    async emit(type, payload) {
        const list = [...(this.handlers.get(type) ?? [])];
        const settled = await Promise.allSettled(
            list.map(async (handler) => handler({ type, payload })),
        );
        for (const outcome of settled) {
            if (outcome.status === "rejected") {
                this.errors.push({ type, message: describeError(outcome.reason) });
            }
        }
        return list.length;
    }
}
