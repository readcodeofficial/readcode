package hotel;

import java.util.ArrayList;
import java.util.List;

/** Small collaborators of the booking service. */
public final class Services {
    private Services() {
    }

    public interface Notifier {
        void bookingConfirmed(String guest, String room, long totalCents);
    }

    public interface RoomInventory {
        boolean reserve(String room, int nights);
    }

    public static final class RateCalculator {
        public long total(String room, int nights) {
            long perNight = room.startsWith("suite") ? 30000 : 12000;
            return perNight * nights;
        }
    }

    public static final class InMemoryInventory implements RoomInventory {
        private final List<String> reserved = new ArrayList<>();

        @Override
        public boolean reserve(String room, int nights) {
            if (reserved.contains(room)) return false;
            reserved.add(room);
            return true;
        }
    }

    public static final class LogNotifier implements Notifier {
        public final List<String> sent = new ArrayList<>();

        @Override
        public void bookingConfirmed(String guest, String room, long totalCents) {
            sent.add(guest + " " + room + " " + totalCents);
        }
    }
}
