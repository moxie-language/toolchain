package dev.moxie.ij.run;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;

/**
 * The dev server behind a wasm run. It serves the emitted directory, adds the
 * two headers the wasm page needs for threads, and answers /index.html from a
 * generated loader when the program has no page of its own.
 *
 * <p>It is a dev server, not a web server: no caching, no compression, no
 * range requests. The point is that a rebuild is visible on the next reload.
 */
public final class MoxieWasmServer {
    private final HttpServer server;
    private final Path root;
    private final Path shim;
    private final int port;

    public MoxieWasmServer(Path root, Path shim, int port) throws IOException {
        this.root = root;
        this.shim = shim;
        this.port = port;
        this.server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 0);
        server.createContext("/", this::handle);
        server.setExecutor(null);
    }

    public void start() {
        server.start();
    }

    public void stop() {
        server.stop(0);
    }

    public String url() {
        return "http://127.0.0.1:" + port + "/";
    }

    private void handle(HttpExchange ex) throws IOException {
        String path = ex.getRequestURI().getPath();
        if (path.equals("/") || path.equals("/index.html")) {
            byte[] page = indexPage();
            send(ex, "text/html; charset=utf-8", page);
            return;
        }
        if (path.equals("/moxie.js")) {
            if (Files.isReadable(shim)) {
                send(ex, "text/javascript", Files.readAllBytes(shim));
            } else {
                send(ex, "text/plain", ("missing shim: " + shim).getBytes(StandardCharsets.UTF_8));
            }
            return;
        }
        Path file = root.resolve(path.startsWith("/") ? path.substring(1) : path).normalize();
        if (!file.startsWith(root) || !Files.isReadable(file) || Files.isDirectory(file)) {
            ex.sendResponseHeaders(404, -1);
            ex.close();
            return;
        }
        send(ex, contentType(file.getFileName().toString()), Files.readAllBytes(file));
    }

    private void send(HttpExchange ex, String type, byte[] body) throws IOException {
        ex.getResponseHeaders().add("Content-Type", type);
        ex.getResponseHeaders().add("Cross-Origin-Opener-Policy", "same-origin");
        ex.getResponseHeaders().add("Cross-Origin-Embedder-Policy", "require-corp");
        ex.getResponseHeaders().add("Cache-Control", "no-store");
        ex.sendResponseHeaders(200, body.length);
        try (OutputStream out = ex.getResponseBody()) {
            out.write(body);
        }
    }

    private static String contentType(String name) {
        if (name.endsWith(".wasm")) return "application/wasm";
        if (name.endsWith(".js")) return "text/javascript";
        if (name.endsWith(".html")) return "text/html; charset=utf-8";
        if (name.endsWith(".css")) return "text/css";
        if (name.endsWith(".json")) return "application/json";
        return "application/octet-stream";
    }

    /**
     * The loader page for a program with no page of its own. It loads the
     * standard wasm_exec.js and the Moxie shim, then runs app.wasm the way
     * tests/mxtogo/pw.sh does.
     */
    private byte[] indexPage() {
        String page = """
            <!doctype html>
            <meta charset="utf-8">
            <title>moxie</title>
            <style>body{background:#111;color:#ddd;font:13px/1.4 ui-monospace,monospace;margin:0;padding:1rem}</style>
            <pre id="out"></pre>
            <script src="/wasm_exec.js"></script>
            <script src="/moxie.js"></script>
            <script>
            (async () => {
              const out = document.getElementById('out');
              const write = (s) => { out.textContent += s; };
              const go = new Go();
              const wasm = await WebAssembly.instantiateStreaming(fetch('/app.wasm'), go.importObject);
              if (window.moxieShim) window.moxieShim(write);
              go.run(wasm.instance);
            })().catch(e => {
              document.getElementById('out').textContent = String(e);
            });
            </script>
            """;
        return page.getBytes(StandardCharsets.UTF_8);
    }
}
