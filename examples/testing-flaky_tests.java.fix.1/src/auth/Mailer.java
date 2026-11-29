package auth;

/** Sends a login code to a user's email address. */
public interface Mailer {
    void send(String email, String code);
}
