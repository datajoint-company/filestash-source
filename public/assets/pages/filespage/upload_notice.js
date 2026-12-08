// The pipeline only picks up what lands under inbox/ at the root of the connection.
export function isInboxPath(path) {
    return /^\/inbox(\/|$)/.test(path || "");
}

// Decides whether the upload notice shows. Whether it applies is decided when the
// upload starts: the user may navigate away from inbox/ before it ends.
export function createUploadNotice({ enabled, show }) {
    let pending = false;
    return {
        started(path) {
            if (enabled() && isInboxPath(path)) pending = true;
        },
        // A batch with nothing to upload never finishes in the queue, so disarm here.
        batch(batch) {
            if (!batch.tasks || batch.tasks.length === 0) pending = false;
            return batch;
        },
        finished(anySucceeded) {
            if (pending && anySucceeded) show();
            pending = false;
        },
    };
}
