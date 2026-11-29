package media;

import java.util.Set;

/** Decides whether an uploaded photo id is acceptable before any work is queued for it. */
public final class PhotoIdPolicy {
    private static final int MAX_LENGTH = 64;
    private static final Set<Character> EXTRA = Set.of('-', '_', '.');

    private PhotoIdPolicy() {
    }

    public static boolean isValid(String photoId) {
        if (photoId == null || photoId.isBlank() || photoId.length() > MAX_LENGTH) return false;
        for (char c : photoId.toCharArray()) {
            if (!Character.isLetterOrDigit(c) && !EXTRA.contains(c)) return false;
        }
        return !photoId.startsWith(".");
    }

    public static String normalize(String photoId) {
        return photoId.trim().toLowerCase();
    }
}
