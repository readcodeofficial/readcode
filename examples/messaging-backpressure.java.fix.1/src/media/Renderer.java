package media;

/** Produces the thumbnail images for one uploaded photo. */
public interface Renderer {
    void render(String photoId);
}
