export class TransientError extends Error {
    constructor(message, code = "ETRANSIENT") {
        super(message);
        this.name = "TransientError";
        this.code = code;
        this.retryable = true;
    }
}

export class PermanentError extends Error {
    constructor(message, code = "EPERMANENT") {
        super(message);
        this.name = "PermanentError";
        this.code = code;
        this.retryable = false;
    }
}

export class RetryExhaustedError extends Error {
    constructor(attempts, cause) {
        super(`gave up after ${attempts} attempts: ${cause.message}`);
        this.name = "RetryExhaustedError";
        this.attempts = attempts;
        this.cause = cause;
        this.retryable = false;
    }
}

export function isRetryable(error) {
    return Boolean(error && error.retryable);
}

export function describeError(error) {
    if (error instanceof Error) {
        return `${error.name}: ${error.message}`;
    }
    return String(error);
}
