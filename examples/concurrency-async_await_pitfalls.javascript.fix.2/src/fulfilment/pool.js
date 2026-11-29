export async function runPool(items, limit, worker, hooks = {}) {
    if (!Number.isInteger(limit) || limit < 1) {
        throw new RangeError("limit must be a positive integer");
    }

    const results = new Array(items.length);
    let cursor = 0;
    let inFlight = 0;

    async function lane() {
        while (cursor < items.length) {
            const index = cursor++;
            inFlight++;
            if (hooks.onStart) {
                hooks.onStart(index, inFlight);
            }
            try {
                const value = await worker(items[index], index);
                results[index] = { ok: true, value };
            } catch (error) {
                results[index] = { ok: false, error };
            } finally {
                inFlight--;
            }
        }
    }

    const lanes = [];
    for (let i = 0; i < Math.min(limit, items.length); i++) {
        lanes.push(lane());
    }
    await Promise.all(lanes);
    return results;
}
