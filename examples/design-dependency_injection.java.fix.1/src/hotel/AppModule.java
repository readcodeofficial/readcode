package hotel;

import hotel.Services.InMemoryInventory;
import hotel.Services.LogNotifier;
import hotel.Services.Notifier;
import hotel.Services.RateCalculator;
import hotel.Services.RoomInventory;

/** The production wiring: which implementation backs each interface. */
public final class AppModule {
    private AppModule() {
    }

    public static Container build() {
        Container c = new Container();
        c.singleton(RateCalculator.class, k -> new RateCalculator());
        c.singleton(RoomInventory.class, k -> new InMemoryInventory());
        c.singleton(Notifier.class, k -> new LogNotifier());
        c.singleton(BookingService.class, k -> new BookingService(
                k.resolve(RoomInventory.class), k.resolve(RateCalculator.class), k.resolve(Notifier.class)));
        return c;
    }
}
