import { isInboxPath } from "./upload_notice.js";

// DataJoint: what the file list shows above itself. Where the user can upload: the
// drop box text. Elsewhere outside inbox/ (the project root, other folders): a
// pointer to inbox/, which is where uploads go. Inside inbox/ without upload rights
// (a guest) nothing, since a pointer to the folder you are in helps no one.
export function uploadHint(path, canUpload, { dropzone = "", outside = "" } = {}) {
    if (canUpload) return dropzone ? { text: dropzone, droppable: true } : null;
    if (outside && !isInboxPath(path)) return { text: outside, droppable: false };
    return null;
}
