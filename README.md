![screenshot](https://raw.githubusercontent.com/mickael-kerjean/filestash_images/master/.assets/photo.jpg)

# What is this?

<p>
     Actively developed since 2017, Filestash started its life as a Dropbox-like file manager that speaks every storage protocol: <a href="https://www.filestash.app/ssh-file-transfer.html">SFTP</a>, <a href="https://www.filestash.app/s3-browser.html">S3</a>, <a href="https://www.filestash.app/smb-client.html">SMB</a>, <a href="https://www.filestash.app/webdav-client.html">WebDAV</a>, IPFS, <a href="https://www.filestash.app/ftp-client.html">FTP</a>, NFS, and <a href="https://www.filestash.app/docs/plugin/#storage">everything else</a> <sub>(probably the oddest <a href="https://demo.filestash.app/login?type=webdav&url=https://webdav.filestash.app/&next=/view/Documents/office.docx">Babel fish</a> in the Universe)</sub>
</p>

<p>
    It grew into what we want to be the world's best file management platform. The world has enough silos to lock your data in. What is missing is the tooling to give those existing silos the Dropbox++ treatment with:
</p>

<ol>
    <li><strong>Web client</strong> <i>(the file manager available from your browser)</i>: <a href="https://www.filestash.app/docs/install-and-upgrade/#configuration">documentation</a> / <a href="https://www.filestash.app/img/screenshots/feature1.png">screenshot</a> / <a href="https://demo.filestash.app">demo</a></li>
    <li><strong>Native client for humans</strong> <i>(the folder that syncs across your devices)</i>: <a href="https://github.com/mickael-kerjean/fdrive">repo</a> / screenshots for <a href="https://downloads.filestash.app/img/app-filestash-www-img-screenshots-fdrive-mac.png">mac</a>, <a href="https://downloads.filestash.app/img/app-filestash-www-img-screenshots-fdrive-windows.png">windows</a>, <a href="https://downloads.filestash.app/img/app-filestash-www-img-screenshots-fdrive-linux.png">linux</a>, <a href="https://downloads.filestash.app/img/app-filestash-www-img-screenshots-fdrive-android.png">android</a></li>
    <li><strong>Native client for agents</strong> <i>(A shared folder that syncs for your agents)</i>: <a href="https://www.filestash.app/agents/">documentation</a> / <a href="https://www.filestash.app/docs/guide/agents.html#example">demo</a> </li>
    <li><strong>Gateways</strong> <i>(to expose your data over any protocol)</i>: <a href="https://www.filestash.app/docs/guide/sftp-gateway.html#working-example">showcase</a> </li>
</ol>

<p>
    The philosophy that guides this project is: "anything that's not a fundamental truth of the universe lives in a plugin". That keeps the core lean and fast, and the opinions replaceable, so when your requirements get deep or weird, the answer is a plugin.
</p>

# Key Features

<ul>
    <li><a href="#plugins">Plugin Driven Architecture</a>: everything that matters is a plugin, browse the <a href="https://www.filestash.app/docs/plugin/">ecosystem</a> or <a href="https://www.filestash.app/docs/guide/plugin-development.html?origin=github">build your own</a>. With this approach, you get exactly what you need without overhead and bloat.</li>
    <li>Universal Access: the web client is just one way to access your data (albeit an awesome one, handcrafted in vanilla JS). <a href="https://www.filestash.app/docs/api/#api">APIs</a> and <a href="https://www.filestash.app/docs/guide/storage-gateway.html?origin=github">Gateways</a> let you also expose your data over protocols like <a href="https://www.filestash.app/docs/guide/sftp-gateway.html?origin=github">SFTP</a>, S3, FTP, WebDAV, <a href="https://www.filestash.app/docs/guide/mcp-gateway.html?origin=github">MCP</a>, and AS2.</li>
    <li><a href="https://www.filestash.app/docs/plugin/#storage">Integrations</a>: our explicit goal is to support 100% of storage and authentication technologies on the market. Beyond your usual options, you can go much further, like a <a href="https://www.filestash.app/docs/guide/virtual-filesystem.html?origin=github">virtual filesystem</a> delegating authentication to your <a href="https://github.com/mickael-kerjean/filestash/tree/master/server/plugin/plg_authenticate_wordpress">WordPress site</a> and using its roles to drive <a href="https://www.filestash.app/docs/guide/authorization.html#option-2-rbac">RBAC authorization</a>.</li>
    <li><a href="https://www.filestash.app/docs/guide/workflow-engine.html">Workflow Engine</a>: automate anything that happens to your files by chaining actions on events, from simple notifications via Slack or email to full on MFT pipelines and everything in between.</li>
    <li>File Apps: use any of the existing apps or <a href="https://www.filestash.app/docs/guide/plugin-development.html#xdg-open-plugins-in-depth">build your own</a>, from astronomy to embroidery and everything in between like:
        <ul>
            <li><a href="https://demo.filestash.app/assets/plugin/application_photography.zip">photography</a>: heif, nef, raf, <a href="https://www.filestash.app/tools/tiff-viewer.html">tiff</a>, raw, arw, sr2, srf, nrw, cr2, crw, x3f, pef, rw2, orf, mrw, mdc, mef, mos, dcr, kdc, 3fr, erf and srw</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_photography.zip">astronomy</a>: <a href="https://www.filestash.app/tools/fits-viewer.html">fits</a>, <a href="https://www.filestash.app/tools/xisf-viewer.html">xisf</a></li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_science.zip">science</a>: with latex, plantuml & pandoc compilers</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_musician.zip">music</a>: mid, midi, gp4 and gp5</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_gis.zip">GIS</a>: <a href="https://www.filestash.app/tools/geojson-viewer.html">geojson</a>, <a href="https://www.filestash.app/tools/shp-viewer.html">shp</a>, gpx, wms and <a href="https://www.filestash.app/tools/dbf-viewer.html">dbf</a></li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_engineering.zip">data engineering</a>: <a href="https://www.filestash.app/tools/parquet-viewer.html">parquet</a>, <a href="https://www.filestash.app/tools/arrow-viewer.html">arrow</a>, <a href="https://www.filestash.app/tools/feather-viewer.html">feather</a>, <a href="https://www.filestash.app/tools/avro-viewer.html">avro</a>, <a href="https://www.filestash.app/tools/orc-viewer.html">orc</a>, <a href="https://www.filestash.app/tools/hdf5-viewer.html">hdf5</a>, <a href="https://www.filestash.app/tools/hdf5-viewer.html">h5</a>, <a href="https://www.filestash.app/tools/netcdf-viewer.html">netcdf</a>, <a href="https://www.filestash.app/tools/netcdf-viewer.html">nc</a>, rds, rda and rdata</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_dev.zip">dev</a>: a, so, o, dylib, dll, tar, tgz, zip, har, cap, pcap, pcapng and <a href="https://www.filestash.app/tools/sqlite-viewer.html">sqlite</a></li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_creative.zip">creative work</a>: svg, <a href="https://www.filestash.app/tools/psd-viewer.html">psd</a>, ai, <a href="https://www.filestash.app/tools/sketch-viewer.html">sketch</a>, <a href="https://www.filestash.app/tools/cdr-viewer.html">cdr</a>, woff, woff2, ttf, otf, eot, exr, tga, pgm, ppm, dds, ktx, dpx, pcx, xpm, pnm, xbm, aai, xwd, cin, pbm, pcd, sgi, wbmp and rgb</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_biomed.zip">biomedical</a>: dicom, sam, bam, cif, pdb, xyz, sdf, mol, mol2 and mmtf</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_autodesk.zip">autodesk</a>: <a href="https://www.filestash.app/tools/dwg-viewer.html">dwg</a> and <a href="https://www.filestash.app/tools/dxf-viewer.html">dxf</a></li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_adobe.zip">adobe</a>: <a href="https://www.filestash.app/tools/psd-viewer.html">psd</a>, ai, <a href="https://www.filestash.app/tools/xd-viewer.html">xd</a>, <a href="https://www.filestash.app/tools/dng-viewer.html">dng</a>, <a href="https://www.filestash.app/tools/eps-viewer.html">postscript</a>, aco, ase, swf</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_3d.zip">3d</a>: fbx, gltf, obj, stl, step, mesh, ifc, dae</li>
            <li><a href="https://demo.filestash.app/assets/plugin/application_embroidery.zip">embroidery</a>: dgt, dst, dsb, dsz, edr, exp, 10o, col, hus, inf, jef, ksm, pcm, pcs, pes, sew, shv, sst, tap, u01, vip, vp3 and xxx</li>
            <li><a href="https://github.com/mickael-kerjean/filestash/tree/master/server/plugin/plg_widget_pgp">e2e</a>: pgp, gpg</li>
        </ul>
    </li>
    <li>Themes: <br>
        <img src="https://www.filestash.app/img/screenshots/theme_github.png" height="150" />
        <img src="https://www.filestash.app/img/screenshots/theme_apple.png" height="150" />
        <img src="https://www.filestash.app/img/screenshots/theme_dropbox.png" height="150" />
        <img src="https://www.filestash.app/img/screenshots/theme_ibm.png" height="150" />
    </li>
    <li>AI features for <a href="https://www.filestash.app/docs/guide/search.html">search</a>, <a href="https://www.filestash.app/features/smart-folder.html">smart folders</a> and OCRs.</li>
    <li>... and much <sub>much <sub>more (versioning, audit, public site, antivirus, quota, chat, chromecast support, on demand video transcoding, mounting shared links as network drive, ...)</sub></sub> As a rule of thumb, if your problem involves files, we either already <a href="https://www.filestash.app/docs/plugin/">have a plugin</a> for it or can make a plugin for it</li>
</ul>

# Plugins

**Malleability** isn't an afterthought, it's the whole architecture:

> anything that's not a fundamental truth of the universe lives in a plugin

Taken literally, the "truths of the universe" are a set of [core interfaces](https://github.com/mickael-kerjean/filestash/tree/master/server/pkg/core), one for every key component of Filestash, and they're yours to implement (storage, authentication, authorisation, search, thumbnailing, apps, middleware, frontend changes, ...)

The oldest one is the storage interface, the one at work whenever you connect to a storage:

```go
type IBackend interface {
	Ls(path string) ([]os.FileInfo, error)
	Stat(path string) (os.FileInfo, error)
	Cat(path string) (io.ReadCloser, error)
	Mkdir(path string) error
	Rm(path string) error
	Mv(from string, to string) error
	Save(path string, file io.Reader) error
	Touch(path string) error
}
```

Historically, plugins were made in Go and [compiled in](https://www.filestash.app/docs/guide/plugin-development.html#compiled-plugin). Today there's a second path: [runtime plugins](https://www.filestash.app/docs/guide/plugin-development.html#runtime-plugins), a zip you drop in the plugins folder. The zip can reshape the frontend and it can carry wasm implementing the very same core interfaces. That wasm runs in a VM with tight control on permissions: no declared network host, no way to phone home. Installing a plugin doesn't mean trusting it with everything.

For example:
```rust
use filestash::*;

#[derive(Default)]
pub struct Plugin;

impl Authorisation for Plugin {
    fn ls(&self, _ctx: &Context, path: &str) -> Decision {
        self.check(path)
    }
    fn cat(&self, _ctx: &Context, path: &str) -> Decision { ... }
    fn stat(&self, _ctx: &Context, path: &str) -> Decision { ... }
}

impl Plugin {
    fn check(&self, path: &str) -> Decision {
        if path.split("/").any(|segment| segment == "top_secret") {
            log::warn!("[TOPSECRET] access denied: beware of the leopard");
            return Decision::Deny;
        }
        Decision::Allow
    }
}

register!(Plugin: Authorisation);
```
These few lines give you a readonly view of your data where every folder named "top_secret" is off limits. For more examples, browse the [plugin folder](https://github.com/mickael-kerjean/filestash/tree/master/server/plugin), [the runtime plugin cookbook](https://github.com/mickael-kerjean/filestash/tree/master/server/plugin/plg_runtime_cookbook), and [the plugin marketplace](https://www.filestash.app/docs/plugin).

And to be clear, code is the power-user path, there are [no code options](https://www.filestash.app/docs/guide/authorization.html)

# Getting Started

<details><summary>Standard installation procedure</summary><a href="https://www.filestash.app/docs/?origin=github">the guide</a>, <a href="https://www.filestash.app/docs/plugin/?origin=github">plugin inventory</a></details>

<details><summary>Engineering manual</summary><a href="https://www.filestash.app/docs/guide/plugin-development.html">create your own plugins</a>, <a href="https://www.filestash.app/2026/09/10/rust-runtime-plugin/">rust plugins</a>, <a href="https://github.com/mickael-kerjean/filestash/tree/master/server/plugin/plg_runtime_cookbook">runtime plugin cookbook</a>, <a href="https://github.com/mickael-kerjean/filestash/tree/master/server/plugin">plugin collection</a></details>

<details><summary>🐟 Mostly harmless ROT13 transmission intercepted</summary><a href="https://en.wikipedia.org/wiki/ROT13">Svaq gur Onory svfu</a></details>

# DataJoint fork: developer documentation

This is DataJoint's modified Filestash (see [NOTICE.md](NOTICE.md)). It adds the `s3_oidc`
backend, settings read from the environment, and a few Files-tab features listed below.

## Local build

The image builds from this checkout (Go 1.27). Pass `BUILD_REF`: without it the build reads
the commit from git, and stops if neither gives one.

```bash
docker build -f docker/Dockerfile.debug --build-arg BUILD_REF=$(git rev-parse HEAD) -t filestash:local .
docker run --rm -p 8334:8334 --env-file example.env filestash:local
```

The server listens on HTTPS with a self-signed certificate (`plg_starter_https`). API calls
need the header `X-Requested-With: XmlHttpRequest`, which any client can send. `FS_API_ENABLE`
covers only requests without a session cookie: it does not stop a signed-in browser, or anyone
holding its cookie, from calling the API. `example.env` lists every `FS_*` setting with an
example value.

## Local S3 store

`docker/docker-compose.yml` has a SeaweedFS service under the `local` profile, with one
key pair in `docker/seaweedfs/s3.json` (`devaccesskey` / `devsecretkey`):

```bash
BUILD_REF=$(git rev-parse HEAD) docker compose -f docker/docker-compose.yml --profile local up -d --build s3 app
docker run --rm --network docker_default -e AWS_ACCESS_KEY_ID=devaccesskey -e AWS_SECRET_ACCESS_KEY=devsecretkey \
  -e AWS_DEFAULT_REGION=us-east-1 amazon/aws-cli --endpoint-url http://s3:8333 s3 mb s3://demo
```

Then sign in with the plain `s3` backend: endpoint `http://s3:8333` and the keys above. Without
a role, the session shows no write controls. To test uploads and deletes, also pass a role
ending in `_researcher`, which only drives the controls (the keys decide what S3 allows):

```bash
curl -k -c cookies -H 'X-Requested-With: XmlHttpRequest' -H 'Content-Type: application/json' \
  -d '{"type":"s3","endpoint":"http://s3:8333","access_key_id":"devaccesskey","secret_access_key":"devsecretkey","session_role_arn":"arn:aws:iam::000000000000:role/local_researcher","path":"/demo/"}' \
  https://localhost:8334/api/session
```

`path` makes the bucket the root of the connection, as `s3_oidc` does with the project
folder: the upload notice only fires for `inbox/` at that root. The same works as a link:
`https://localhost:8334/login#type=s3&endpoint=http://s3:8333&access_key_id=devaccesskey&secret_access_key=devsecretkey&session_role_arn=arn:aws:iam::000000000000:role/local_researcher&path=/demo/`

`s3_oidc` needs Keycloak and AWS STS, so it is not part of this local stack.

## Settings from the environment

```bash
# s3_oidc defaults; the Admin Console can override them
export FS_S3_OIDC_CLIENT_ID='works'
export FS_S3_OIDC_CLIENT_SECRET='xxx'
export FS_S3_OIDC_CLIENT_AUD='workss3'
export FS_S3_OIDC_TOKEN_ENDPOINT='https://keycloak.example.org/realms/datajoint/protocol/openid-connect/token'
export FS_S3_OIDC_DEFAULT_ROLE_ARN='arn:aws:iam::111111111111:role/acme-lab_ephys_researcher'
export FS_S3_OIDC_DEFAULT_BUCKET='example-bucket'
export FS_S3_OIDC_DEFAULT_REGION='us-east-2'
export FS_S3_OIDC_SUPPORT_GROUP='datajoint'
export FS_S3_OIDC_STS_DURATION=3600
export FS_IFRAME_OVERRIDE='https://portal.example.org'
# Served as /custom.css
export FS_CUSTOM_CSS=''
export FS_UPLOAD_BUTTON='true'
export FS_REFRESH_AFTER_UPLOAD='true'
export FS_FILEPAGE_DEFAULT_VIEW='list'
export FS_UPLOAD_CHUNK_SIZE='0'
export FS_FILEPAGE_DEFAULT_SORT='date'
export FS_ZIP_TIMEOUT='600'
export FS_SHARE_ENABLE='false'
# Banner shown when an upload into inbox/ finishes, until the user closes it (empty: none)
export FS_UPLOAD_NOTICE='Your upload is complete. It may take 2–3 minutes for the pipeline to begin data processing.'
# Drop box shown in every folder the user can upload to (empty: none)
export FS_UPLOAD_DROPZONE='Drag and drop your files or folders here to upload them.'
# Shown instead, outside inbox/, where the user cannot upload (empty: none)
export FS_UPLOAD_DROPZONE_OUTSIDE='To upload data, open the inbox folder and drag and drop your files or folders there.'
# Where this version's source is published, linked from /about (AGPL-3.0 section 13)
export FS_SOURCE_URL='https://github.com/datajoint-company/filestash-source/tree/datajoint-<version>'
# Off unless set: the /api/session/token page, which shows the session token to copy into a sync client
export FS_SESSION_TOKEN_ENABLE='false'
# Off unless set: an s3 session without keys uses the server's own AWS identity (env, instance or pod role)
export FS_S3_AMBIENT_CREDENTIALS='false'
# Off unless set: upstream's workflows (triggers on file events; actions can send email or call URLs)
export FS_WORKFLOW_ENABLE='false'
```

An `FS_*` variable sets a setting's **default**, not its value. A value saved through the
Admin Console is stored separately and wins. In the Kubernetes deployment the state directory
is not persisted, so a console edit is lost on restart: keep settings in deployment config.

## Files-tab features

- **Drop box** (`FS_UPLOAD_DROPZONE`), a **pointer to `inbox/`** where the user cannot upload
  (`FS_UPLOAD_DROPZONE_OUTSIDE`), and **upload notice** (`FS_UPLOAD_NOTICE`, only for
  uploads into `inbox/` at the root of the connection, shown once the upload finishes, until the user closes it or reloads the page).
- **Write controls follow the project IAM** (`s3` sessions from `s3_oidc`): upload, create, rename, move
  and delete only under the project's `inbox/` and `outbox/`; researchers get no delete, rename or move.
  The project is read from the session's role and bucket (`<org>_<project>_<tier>` owns `/<bucket>/<org>_<project>/`).
- **Copy path** and **delete** icons on each row. Delete is hidden where the backend reports
  `can_delete: false` (guest roles).
- **Folder count:** the current folder in the tree shows the number of files under it,
  subfolders included, and their total size (`/api/files/count`). Parent folders are not counted.
  Inside an S3 bucket this is one paginated listing, unless an authorization hook may refuse a
  subfolder; otherwise the folders are walked, checking each one. The count stops at 10,000 files,
  or at 1,000 folder listings, and then shows "10,000+". A folder the storage refuses answers 403.

## Signing in from a URL

`https://localhost:8334/login#type=s3_oidc&token=xxx` signs the user in and opens the bucket.
The parameters go in the URL fragment so the token stays out of server and proxy logs. You can
also pass `role_arn`, `region` (for a role without `GetBucketLocation`) and `path` (for example
`/example-bucket/acme-lab_ephys/`). Or pass only `project`
(`/login#type=s3_oidc&project=acme-lab_ephys&token=xxx`) to derive `path`, `region` and
`role_arn` from the configured defaults.

## How to Enable Internal Token Exchange in KeyCloak

1. Turn on "preview" features (possibly only `token-exchange` is enough) and `kubectl apply` the updated KeyCloak deployment.
2. Go to target client and turn on Permissions enabled switch in top level permissions tab.
3. Click on the `token-exchange` permission and note the client that it redirects to, in our case it was `realm-management`.
4. Go to `realm-management` Authorization -> Policies, then create a policy of Client type.
    1. Name is `target-client-exchange`, and set the client to the source client (`works` for us)
    2. Logic `positive`, and save the policy.
5. Go back to target client, `workss3`, Permissions top level tab, click `token-exchange` permission again, and then add the `target-client-exchange` policy to permission and save
    1. Permission should be unanimous
6. Test:

```bash
curl -L -X POST \
    -d "client_id=<source client ID, e.g. works>" \
    -d "client_secret=<source client secret>" \
    --data-urlencode "grant_type=urn:ietf:params:oauth:grant-type:token-exchange" \
    -d "subject_token=<source client access token>" \
    --data-urlencode "requested_token_type=urn:ietf:params:oauth:token-type:refresh_token" \
    -d "audience=<target client>" \
    http://keycloak.example.org/realms/datajoint/protocol/openid-connect/token
```

This request should return an access and refresh token:

```json
{
  "access_token": "<workss3 access token>",
  "expires_in": 35415,
  "refresh_expires_in": 35415,
  "refresh_token": "<workss3 refresh token>",
  "token_type": "Bearer",
  "not-before-policy": 0,
  "session_state": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "scope": "email profile groups"
}
```

Access token decodes to:

```json
{
  "exp": 1729917199,
  "iat": 1729881784,
  "auth_time": 1729873999,
  "jti": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "iss": "https://keycloak.example.org/realms/datajoint",
  "aud": [
    "datajoint",
    "acme-lab_ephys",
    "account",
    "workss3"
  ],
  "sub": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "typ": "Bearer",
  "azp": "works",
  "session_state": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "acr": "1",
  "realm_access": {
    "roles": [
      "datajoint",
      "acme-lab_ephys",
      "offline_access",
      "default-roles-datajoint",
      "uma_authorization"
    ]
  },
  "resource_access": {
    "account": {
      "roles": [
        "manage-account",
        "manage-account-links",
        "view-profile"
      ]
    }
  },
  "scope": "email profile groups",
  "sid": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "email_verified": true,
  "name": "Jane Doe",
  "groups": [
    "datajoint",
    "acme-lab_ephys",
    "offline_access",
    "default-roles-datajoint",
    "uma_authorization"
  ],
  "preferred_username": "jdoe",
  "given_name": "Jane",
  "family_name": "Doe",
  "email": "jdoe@example.com"
}
```

For assume role with token in AWS, `workss3` has a User Role Mapping in dedicated scopes, that makes the access token's `aud` the same as the `groups`. Then AWS converts `aud` to `oaud` [under the hood](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_iam-condition-keys.html#condition-keys-wif). `aud` won't be the same as grouops, unless you attach a role to the group via the User Role Mapping.


# Support

- Commercial Users → [support contract](https://www.filestash.app/pricing/?origin=github)
- For individuals:
  - [#filestash](https://kiwiirc.com/nextclient/#irc://irc.libera.chat/#filestash?nick=guest??) on IRC (libera.chat)
  - Bitcoin: `3LX5KGmSmHDj5EuXrmUvcg77EJxCxmdsgW`
  - [Open Collective](https://opencollective.com/filestash)


# Why

Familiar with the infamous comment from Dropbox's launch on HN? In my memory it goes like this:

<img src="https://raw.githubusercontent.com/mickael-kerjean/filestash_images/master/.assets/hn.png" />

# Credits

Filestash stands on the shoulders of: [contributors](https://github.com/mickael-kerjean/filestash/graphs/contributors), folks developing [awesome libraries](https://github.com/mickael-kerjean/filestash/blob/master/go.mod), [BrandonM](https://news.ycombinator.com/user?id=BrandonM), a whole bunch of C stuff (the [C standard library](https://imgs.xkcd.com/comics/dependency.png), [libjpeg](https://libjpeg-turbo.org/), [libpng](https://www.libpng.org/pub/png/libpng.html), [libgif](https://giflib.sourceforge.net/), [libraw](https://www.libraw.org/about) and many more), [fontawesome](https://fontawesome.com), [material](https://material.io/icons/), [Browser stack](https://www.browserstack.com/) to let us test on real devices, and the many guys from Nebraska and elsewhere who have been thanklessly maintaining the critical pieces that Filestash sits on top:

<img src="https://imgs.xkcd.com/comics/dependency.png" alt="so long, and thanks for all the fish" />
