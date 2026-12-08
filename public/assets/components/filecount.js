// Same units as the sizes in the file list, one decimal above bytes.
export function formatBytes(bytes) {
    const units = ["B", "KB", "MB", "GB", "TB"];
    let i = 0;
    while (bytes >= 1024 && i < units.length - 1) {
        bytes /= 1024;
        i++;
    }
    return (i === 0 ? bytes : Math.round(bytes * 10) / 10) + units[i];
}

// The label for a /api/files/count result. A capped count holds only the first
// files listed, so both numbers are lower bounds.
export function countLabel({ count, size, capped }) {
    const n = count.toLocaleString("en-US") + (capped ? "+" : "");
    const bytes = formatBytes(size) + (capped ? "+" : "");
    return {
        text: `${n} · ${bytes}`,
        title: `${n} files, ${bytes}, in this folder and its subfolders`,
    };
}

// Cached count requests by folder path (ending in "/"). A change drops every
// cached folder above it, since all of them now hold a different total; a
// request that is no longer the current one for its folder must not be painted.
export function createCountCache(load) {
    const entries = new Map();
    return {
        has: (path) => entries.has(path),
        get(path) {
            if (!entries.has(path)) {
                const request = load(path).catch(() => {
                    if (entries.get(path) === request) entries.delete(path);
                    return null;
                });
                entries.set(path, request);
            }
            return entries.get(path);
        },
        isCurrent: (path, request) => entries.get(path) === request,
        invalidate(changedPath) {
            for (const path of [...entries.keys()]) {
                if (changedPath.indexOf(path) === 0) entries.delete(path);
            }
        },
        clear: () => entries.clear(),
    };
}
