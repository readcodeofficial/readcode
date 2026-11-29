package auth;

/** Produces one-time login codes. */
public interface CodeGenerator {
    String next();
}
