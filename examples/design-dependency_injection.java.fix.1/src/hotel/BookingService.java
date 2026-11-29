package hotel;

import hotel.Services.Notifier;
import hotel.Services.RateCalculator;
import hotel.Services.RoomInventory;

/** Books a room and confirms it to the guest. */
public final class BookingService {
    private final RoomInventory inventory;
    private final RateCalculator rates;
    private final Notifier notifier;

    public BookingService(RoomInventory inventory, RateCalculator rates, Notifier notifier) {
        this.inventory = inventory;
        this.rates = rates;
        this.notifier = notifier;
    }

    /** Returns the total price in cents, or -1 when the room is taken. */
    public long book(String guest, String room, int nights) {
        if (!inventory.reserve(room, nights)) return -1;
        long total = rates.total(room, nights);
        notifier.bookingConfirmed(guest, room, total);
        return total;
    }
}
