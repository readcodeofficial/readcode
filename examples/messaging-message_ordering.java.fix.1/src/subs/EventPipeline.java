package subs;

import java.time.Clock;
import java.time.Duration;
import java.util.List;

/** Consumes the subscription topic: holds events briefly so late ones can overtake, then applies them in order. */
public final class EventPipeline {
    private final Resequencer resequencer = new Resequencer();
    private final SubscriptionState state;
    private final Clock clock;
    private final Duration holdBack;

    public EventPipeline(SubscriptionState state, Clock clock, Duration holdBack) {
        this.state = state;
        this.clock = clock;
        this.holdBack = holdBack;
    }

    public void onEvent(SubscriptionEvent event) {
        resequencer.accept(event);
    }

    /** Applies every event that is older than the hold-back window and returns how many were applied. */
    public int flush() {
        long watermark = clock.millis() - holdBack.toMillis();
        List<SubscriptionEvent> ready = resequencer.releaseUpTo(watermark);
        for (SubscriptionEvent event : ready) {
            state.apply(event);
        }
        return ready.size();
    }

    public int pending() {
        return resequencer.buffered();
    }
}
