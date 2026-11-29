package hotel;

import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.function.Function;

/** A minimal dependency-injection container: factories can resolve their own dependencies from it. */
public final class Container {
    private final Map<Class<?>, Function<Container, ?>> factories = new HashMap<>();
    private final Set<Class<?>> prototypes = new HashSet<>();
    private final Map<Class<?>, Object> singletons = new HashMap<>();

    /** One shared instance, created on first use. Registering again replaces the binding. */
    public <T> void singleton(Class<T> type, Function<Container, ? extends T> factory) {
        factories.put(type, factory);
        prototypes.remove(type);
        singletons.remove(type);
    }

    /** A fresh instance on every resolve. */
    public <T> void prototype(Class<T> type, Function<Container, ? extends T> factory) {
        factories.put(type, factory);
        prototypes.add(type);
        singletons.remove(type);
    }

    public <T> T resolve(Class<T> type) {
        Function<Container, ?> factory = factories.get(type);
        if (factory == null) throw new IllegalStateException("no binding for " + type.getSimpleName());
        if (prototypes.contains(type)) return type.cast(factory.apply(this));
        return type.cast(singletons.computeIfAbsent(type, t -> factory.apply(this)));
    }
}
