// Resolves true when the text reached the clipboard. navigator.clipboard needs a secure
// context; the textarea fallback covers plain http and browsers that refuse it.
export function copyToClipboard(str) {
    if (!str) return Promise.resolve(false);
    if (navigator.clipboard && window.isSecureContext) {
        return navigator.clipboard.writeText(str).then(() => true, () => execCopy(str));
    }
    return Promise.resolve(execCopy(str));
}

// execCommand reports failure by returning false, not by throwing.
function execCopy(str) {
    const $t = document.createElement("textarea");
    $t.value = str;
    $t.setAttribute("readonly", "");
    $t.style.position = "fixed";
    $t.style.opacity = "0";
    document.body.appendChild($t);
    $t.select();
    let copied = false;
    try {
        copied = document.execCommand("copy");
    } catch (err) {
        copied = false;
    }
    document.body.removeChild($t);
    return copied === true;
}
