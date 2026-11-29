package fx;

public interface RateProvider {
    Quote fetch(String pair);
}
