package subs;

import java.util.HashMap;
import java.util.Map;

public final class SubscriptionState {
    public enum Status { ACTIVE, PAUSED, CANCELLED }

    private final Map<String, Status> statuses = new HashMap<>();

    /** Applies one event. A cancelled subscription never changes again. */
    public void apply(SubscriptionEvent event) {
        Status current = statuses.get(event.subscriptionId());
        if (current == Status.CANCELLED) {
            return;
        }
        switch (event.type()) {
            case ACTIVATED, RESUMED -> statuses.put(event.subscriptionId(), Status.ACTIVE);
            case PAUSED -> statuses.put(event.subscriptionId(), Status.PAUSED);
            case CANCELLED -> statuses.put(event.subscriptionId(), Status.CANCELLED);
        }
    }

    public Status statusOf(String subscriptionId) {
        return statuses.get(subscriptionId);
    }
}
