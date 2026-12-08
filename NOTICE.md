# Notice

This is a modified version of [Filestash](https://github.com/mickael-kerjean/filestash), licensed under
the GNU Affero General Public License, version 3 (see [LICENSE](LICENSE)). DataJoint modified it from
2024-10-29 onward, and the modified version is distributed under the same license.

The source of the version you are running is linked from its About page (`/about`); the source of
every image DataJoint released from 0.2.7 on is published at https://github.com/datajoint-company/filestash-source.

This tree is the complete source of the version DataJoint released as image 0.3.2 (2026-12-08). Example
settings and documentation name example hosts rather than DataJoint's own.

## Modifications

| Date | What changed |
|---|---|
| 2024-10 to 2024-11 | The `s3_oidc` storage backend (`server/plugin/plg_backend_s3_oidc`): S3 access with short-lived credentials exchanged for the user's OpenID Connect token, with the role checked against the token's groups and roles; its settings from environment variables |
| 2024-11 | The interface trimmed for use inside another application: no home button on error pages and no logout button in the breadcrumb; iframe protection settable from the environment; file permissions set by the user's role |
| 2025-01 to 2025-02 | Bucket parameters passed through; the admin password from the environment; the `s3` and `s3_oidc` backends enabled by default |
| 2025-06 | Continuous integration fixes |
| 2026-09 | An opt-in `assume_role` credential mode for the `s3_oidc` backend |
| 2026-10 | Eight settings of the file browser settable from the environment, with sharing off by default; custom CSS documented |
| 2026-10-21 | This notice; the About page links the source of this version (`FS_SOURCE_URL`); the build can be given its commit (`BUILD_REF`) |
| 2026-11 | Copying a file or folder path to the clipboard; a notice when an upload into `inbox/` starts (`FS_UPLOAD_NOTICE`); a tree of folders and files beside the file list, with the number of files in each opened folder; the `s3_oidc` backend reports an identity provider or STS it cannot reach as a connection error instead of "Permission Denied"; TeX and emacs removed from the image, so org-mode export is no longer available; the image carries runtime libraries instead of development packages |
| 2026-11-27 | Version 0.3.0: rebased onto current upstream Filestash, whose plain-JS frontend replaces the React one; the changes above carried over or rebuilt on it. The drop box (`FS_UPLOAD_DROPZONE`); the upload notice now shown when an upload into `inbox/` finishes; copy-path and delete icons on each row; the tree counts the files of the current folder, subfolders included, and shows their total size; tags (`plg_metadata_sqlite`) not built in; the cookie-less API off unless `FS_API_ENABLE` is set; shared links default to viewer access; folder names in the tree shown as stored, not capitalized; upstream's session-token page (`/api/session/token`) off unless `FS_SESSION_TOKEN_ENABLE` is set; an `s3` session without keys refused instead of using the server's own AWS identity, unless `FS_S3_AMBIENT_CREDENTIALS` is set; `FS_IFRAME_OVERRIDE` read by the core configuration; an `APPLICATION_URL` that carries a scheme kept as given; the `s3_oidc.endpoint` setting removed. Plugins: added from upstream `plg_handler_mcp` and `plg_handler_site` (both off by default), `plg_editor_codemirror` and `plg_license`; `plg_authorisation_readonly` (`FS_READ_ONLY`) added; `plg_authenticate_openid` and `plg_authenticate_saml` no longer built (upstream removed them); `plg_image_transcode` kept, for TIFF, BMP and DICOM previews; the folder tree shown inside a frame too; the create buttons labeled "Create New File" and "Create New Folder"; upstream's workflows off unless `FS_WORKFLOW_ENABLE` is set; HEIC previews and TIFF thumbnails removed (upstream dropped `plg_image_c`'s HEIF and TIFF support, and the image no longer installs libheif or libtiff; `plg_image_transcode` still shows TIFF files full size) |
| 2026-12-03 | Version 0.3.1: moving an `s3` folder moves everything inside it and nothing beside it, and a folder's own marker object is reported as a folder (upstream's S3 fix of 2026-12-03, without its delete part). Deleting an `s3` folder, as changed in 0.3.0, removes only that folder's own keys and removes folder markers last, deepest first |
| 2026-12-04 | Version 0.3.2: in a project, the `s3` backend offers write controls (upload, create, rename, move, delete) only under the project's `inbox/` and `outbox/`, the folders its roles can write to, and none of delete, rename or move to researchers, who cannot delete there (the project and tier come from the session's role and bucket, not its path); elsewhere, outside `inbox/`, the Files tab can show a pointer to `inbox/` instead of the drop box (`FS_UPLOAD_DROPZONE_OUTSIDE`). |
