package warehouse;

/** Units of one SKU held at one location. Mutable, like a managed entity. */
public final class Stock {
    private final String sku;
    private final String location;
    private int quantity;

    public Stock(String sku, String location, int quantity) {
        this.sku = sku;
        this.location = location;
        this.quantity = quantity;
    }

    public String sku() {
        return sku;
    }

    public String location() {
        return location;
    }

    public int quantity() {
        return quantity;
    }

    public void add(int delta) {
        quantity += delta;
    }
}
