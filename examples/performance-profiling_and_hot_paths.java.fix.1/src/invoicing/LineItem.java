package invoicing;

public record LineItem(String sku, String category, String region, long netCents) {}
