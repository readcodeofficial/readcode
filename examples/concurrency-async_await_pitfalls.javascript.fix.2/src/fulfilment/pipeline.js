import { runPool } from "./pool.js";
import { createFetchStage, createWorkerStage, failedOutcome } from "./stages.js";
import { aggregate, formatReport } from "./report.js";

const DEFAULT_CONCURRENCY = { fetch: 4, work: 2 };

export async function runFulfilment(orders, deps) {
    const { warehouse, bus, sleep, clock, retry } = deps;
    const concurrency = { ...DEFAULT_CONCURRENCY, ...deps.concurrency };
    const startedAt = clock.now();

    await bus.emit("batch.started", { size: orders.length });

    const fetchStage = createFetchStage({ warehouse, sleep, retry });
    const workerStage = createWorkerStage({ warehouse });

    const outcomes = new Array(orders.length);
    const fetched = await runPool(orders, concurrency.fetch, fetchStage);

    const pending = [];
    fetched.forEach((result, index) => {
        if (result.ok) {
            pending.push({ index, value: result.value });
        } else {
            outcomes[index] = failedOutcome(orders[index], "fetch", result.error);
        }
    });

    const worked = await runPool(
        pending,
        concurrency.work,
        (entry) => workerStage(entry.value),
    );
    worked.forEach((result, position) => {
        const index = pending[position].index;
        outcomes[index] = result.ok
            ? result.value
            : failedOutcome(orders[index], "work", result.error);
    });

    for (const outcome of outcomes) {
        await bus.emit(`order.${outcome.status}`, outcome);
    }

    const summary = aggregate(outcomes, clock.now() - startedAt);
    await bus.emit("batch.completed", summary);

    return { outcomes, summary, report: formatReport(summary) };
}
