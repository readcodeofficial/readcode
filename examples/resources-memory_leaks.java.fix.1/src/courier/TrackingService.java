package courier;

import java.util.HashMap;
import java.util.Map;

/** Opens and closes tracking pages on behalf of web sessions. */
public final class TrackingService {
    private final PositionFeed feed;
    private final Map<String, TrackingPage> pages = new HashMap<>();

    public TrackingService(PositionFeed feed) {
        this.feed = feed;
    }

    public TrackingPage open(String sessionId, String courierId) {
        close(sessionId);
        TrackingPage page = new TrackingPage(feed, courierId);
        pages.put(sessionId, page);
        return page;
    }

    public void close(String sessionId) {
        TrackingPage page = pages.remove(sessionId);
        if (page != null) page.close();
    }

    public int openSessions() {
        return pages.size();
    }
}
