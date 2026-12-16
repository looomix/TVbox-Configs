# Optional Cloudflare Worker template: CORS-friendly mirror of THIS repository's
# public api/ files. It never proxies arbitrary URLs (no open-proxy/SSRF).
# Deploy: wrangler deploy  (optionally set GITHUB_OWNER/GITHUB_REPO/GITHUB_BRANCH)
const ALLOWED_FILE = /^\/api\/(?:[a-zA-Z0-9._-]+\/)*(?:[a-zA-Z0-9._-]+)$/;

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/" || url.pathname === "/healthz") {
      return Response.json({ ok: true, service: "tvbox-configs-mirror" });
    }
    if (request.method !== "GET" && request.method !== "HEAD") {
      return new Response("method not allowed", { status: 405 });
    }
    if (!ALLOWED_FILE.test(url.pathname) || url.pathname.includes("..")) {
      return new Response("not found", { status: 404 });
    }
    const owner = env.GITHUB_OWNER || "looomix";
    const repo = env.GITHUB_REPO || "TVbox-Configs";
    const branch = env.GITHUB_BRANCH || "main";
    const upstream = `https://raw.githubusercontent.com/${owner}/${repo}/${branch}${url.pathname}`;
    const resp = await fetch(upstream, {
      method: request.method,
      cf: { cacheTtl: 300, cacheEverything: true },
    });
    const headers = new Headers(resp.headers);
    headers.set("Access-Control-Allow-Origin", "*");
    headers.set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS");
    // Keep configs text/plain so browsers never try to execute them.
    headers.set("Content-Type", url.pathname.endsWith(".txt") ? "text/plain; charset=utf-8" : "application/json; charset=utf-8");
    headers.set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'");
    headers.set("X-Content-Type-Options", "nosniff");
    headers.delete("Set-Cookie");
    return new Response(request.method === "HEAD" ? null : resp.body, {
      status: resp.status,
      headers,
    });
  },
};