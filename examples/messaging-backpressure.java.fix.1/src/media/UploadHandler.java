package media;

/** Turns an upload into a thumbnail job and answers with an HTTP-style status code. */
public final class UploadHandler {
    private final ThumbnailService thumbnails;

    public UploadHandler(ThumbnailService thumbnails) {
        this.thumbnails = thumbnails;
    }

    /** 202 when the job was queued, 429 when the client should retry later, 400 for an unusable id. */
    public int handle(String photoId) {
        if (!PhotoIdPolicy.isValid(photoId == null ? null : photoId.trim())) return 400;
        return thumbnails.submit(PhotoIdPolicy.normalize(photoId)) ? 202 : 429;
    }
}
