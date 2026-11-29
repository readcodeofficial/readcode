package subs;

public record SubscriptionEvent(String subscriptionId, long occurredAtMillis, Type type) {
    public enum Type { ACTIVATED, PAUSED, RESUMED, CANCELLED }
}
