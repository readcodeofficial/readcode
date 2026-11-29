import { RetryExhaustedError, isRetryable } from "./errors.js";

export function backoffDelay(attempt, baseDelayMs, maxDelayMs = 5000) {
    return Math.min(maxDelayMs, baseDelayMs * 2 ** (attempt - 1));
}

export async function withRetry(operation, options = {}) {
    const { attempts = 3, baseDelayMs = 100, sleep, onRetry } = options;
    if (typeof sleep !== "function") {
        throw new TypeError("withRetry needs a sleep function");
    }

    let lastError;
    for (let attempt = 1; attempt <= attempts; attempt++) {
        try {
            return operation(attempt);
        } catch (error) {
            lastError = error;
            if (!isRetryable(error)) {
                throw error;
            }
            if (attempt < attempts) {
                const delay = backoffDelay(attempt, baseDelayMs);
                if (onRetry) {
                    onRetry({ attempt, delay, error });
                }
                await sleep(delay);
            }
        }
    }
    throw new RetryExhaustedError(attempts, lastError);
}
