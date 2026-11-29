package courier;

/** A courier's reported location. */
public record Position(String courierId, double lat, double lon) {
}
