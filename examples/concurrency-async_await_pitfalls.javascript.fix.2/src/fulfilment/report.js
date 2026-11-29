export function aggregate(outcomes, durationMs) {
    const byStatus = { fulfilled: 0, backordered: 0, failed: 0 };
    let revenueCents = 0;
    let retries = 0;
    const failures = [];
    const slowest = { orderId: null, retries: 0 };

    for (const outcome of outcomes) {
        byStatus[outcome.status] += 1;
        revenueCents += outcome.total;
        retries += outcome.retries;
        if (outcome.retries > slowest.retries) {
            slowest.orderId = outcome.orderId;
            slowest.retries = outcome.retries;
        }
        if (outcome.status === "failed") {
            failures.push({ orderId: outcome.orderId, detail: outcome.detail });
        }
    }

    return {
        total: outcomes.length,
        byStatus,
        revenueCents,
        retries,
        failures,
        mostRetried: slowest.orderId,
        durationMs,
    };
}

function formatMoney(cents) {
    const dollars = Math.floor(cents / 100);
    const rest = String(cents % 100).padStart(2, "0");
    return `$${dollars}.${rest}`;
}

export function formatReport(summary) {
    const lines = [
        `orders: ${summary.total}`,
        `fulfilled: ${summary.byStatus.fulfilled}`,
        `backordered: ${summary.byStatus.backordered}`,
        `failed: ${summary.byStatus.failed}`,
        `revenue: ${formatMoney(summary.revenueCents)}`,
        `retries: ${summary.retries}`,
        `duration: ${summary.durationMs}ms`,
    ];
    if (summary.mostRetried) {
        lines.push(`most retried: ${summary.mostRetried}`);
    }
    for (const failure of summary.failures) {
        lines.push(`  ! ${failure.orderId} ${failure.detail}`);
    }
    return lines.join("\n");
}
