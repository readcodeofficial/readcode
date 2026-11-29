import { withRetry } from "./retry.js";
import { PermanentError, describeError } from "./errors.js";

export function validateOrder(order) {
    const problems = [];
    if (!order || typeof order.id !== "string" || order.id === "") {
        problems.push("missing id");
    }
    if (!order || typeof order.sku !== "string" || order.sku === "") {
        problems.push("missing sku");
    }
    if (!order || !Number.isInteger(order.qty) || order.qty < 1) {
        problems.push("qty must be a positive integer");
    }
    return problems;
}

export function createFetchStage({ warehouse, sleep, retry = {} }) {
    return async function fetchStage(order) {
        const problems = validateOrder(order);
        if (problems.length > 0) {
            throw new PermanentError(`invalid order: ${problems.join(", ")}`, "EINVALID");
        }
        let retries = 0;
        const stock = await withRetry(() => warehouse.lookup(order.sku), {
            attempts: retry.attempts,
            baseDelayMs: retry.baseDelayMs,
            sleep,
            onRetry: () => {
                retries++;
            },
        });
        return { order, stock, retries };
    };
}

export function createWorkerStage({ warehouse }) {
    return async function workerStage(fetched) {
        const { order, stock, retries } = fetched;
        if (stock.available < order.qty) {
            return {
                orderId: order.id,
                status: "backordered",
                total: 0,
                retries,
                detail: `${stock.available} of ${order.qty} in stock`,
            };
        }
        const reservation = await warehouse.reserve(order.id, order.sku, order.qty);
        return {
            orderId: order.id,
            status: "fulfilled",
            total: order.qty * stock.unitPriceCents,
            retries,
            detail: reservation.id,
        };
    };
}

export function failedOutcome(order, stage, error) {
    return {
        orderId: order.id,
        status: "failed",
        total: 0,
        retries: error && error.attempts ? error.attempts - 1 : 0,
        detail: `${stage}: ${describeError(error)}`,
    };
}
