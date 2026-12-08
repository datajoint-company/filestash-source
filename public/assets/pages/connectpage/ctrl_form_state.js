import rxjs from "../../lib/rx.js";

const currentBackend$ = new rxjs.ReplaySubject(1);

export function setCurrentBackend(n) {
    currentBackend$.next(n);
}

export function getCurrentBackend() {
    return currentBackend$.asObservable();
}

export function getURLParams() {
    // DataJoint: an embedding application frames the login page as
    // /login#type=...&token=..., as the React frontend read it: a fragment never
    // reaches a server or proxy log, so the access token stays out of them. Its
    // parameters follow the query string's.
    return [
        ...new URLSearchParams(location.search),
        ...new URLSearchParams(location.hash.replace(/^#/, "")),
    ].reduce((acc, [key, value]) => {
        acc[key] = value;
        return acc;
    }, {});
}
