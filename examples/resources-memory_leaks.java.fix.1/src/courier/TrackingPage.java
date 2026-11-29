package courier;

import java.util.function.Consumer;

/** One open "where is my parcel" page: shows the latest position of the courier it was opened for. */
public final class TrackingPage {
    private final PositionFeed feed;
    private final String courierId;
    private final Consumer<Position> listener = this::onPosition;
    private Position last;
    private boolean open = true;

    public TrackingPage(PositionFeed feed, String courierId) {
        this.feed = feed;
        this.courierId = courierId;
        feed.subscribe(courierId, listener);
    }

    private void onPosition(Position p) {
        last = p;
    }

    public Position lastPosition() {
        return last;
    }

    public void close() {
        if (!open) return;
        open = false;
        feed.unsubscribe(courierId, listener);
    }
}
