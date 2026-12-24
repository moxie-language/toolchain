// Standard Moxie wasm host shim.
//
// It owns the JS channel the emitted runtime writes through and is the place
// where stdout, stderr, stdin, shutdown and (later) domain ports are wired.
// Usage in a browser or Node:
//
//   const h = await Moxie.start({ execSrc, wasmBytes, argv });
//   h.code, h.out, h.err
(function (global) {
  "use strict";

  const workerSrc = `
self.onmessage = async (e) => {
  const d = e.data;
  self.__moxieStart = d.startB64;
  self.__moxieEntry = d.entry;
  self.__moxieSendFrame = (id, b64) => d.port.postMessage({ frame: b64 });
  self.__moxieWrite = (s, isErr) => d.port.postMessage({ out: s, isErr: !!isErr });
  self.__moxieWorkerDone = () => {
    clearInterval(drain);
    d.port.postMessage({ exit: true });
  };
  let pending = [];
  d.port.onmessage = (ev) => {
      if (self.__moxieDeliverFrame) self.__moxieDeliverFrame(ev.data.frame);
    else pending.push(ev.data.frame);
    if (self.__moxieWake) self.__moxieWake();
  };
  (0, eval)(d.execSrc);
  const go = new Go();
  const bin = atob(d.wasmB64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  const inst = await WebAssembly.instantiate(bytes, go.importObject);
  self.__moxieDrain = () => {
    if (self.__moxieDeliverFrame && pending.length) {
      const p = pending;
      pending = [];
      for (const f of p) self.__moxieDeliverFrame(f);
    }
  };
  const drain = setInterval(() => {
      if (self.__moxieDeliverFrame && pending.length) {
      const p = pending;
      pending = [];
      for (const f of p) self.__moxieDeliverFrame(f);
    }
  }, 5);
  try {
    go.run(inst.instance);
  } catch (err) {
    d.port.postMessage({ error: String(err) });
  }
};
`;

  const workerURL = typeof URL !== "undefined" && URL.createObjectURL
    ? URL.createObjectURL(new Blob([workerSrc], { type: "text/javascript" }))
    : null;
  let nextDomain = 1;
  const domains = new Map();

  class Moxie {
    static async start(opts) {
      const out = [];
      const err = [];
      const state = { code: 0, running: true };
      const stdout = opts.stdout || ((s) => out.push(s));
      const stderr = opts.stderr || ((s) => err.push(s));

      global.__moxieWrite = (s, isErr) => {
        if (isErr) stderr(s);
        else stdout(s);
      };
      global.__moxieExit = (c) => {
        state.code = c | 0;
      };
      let shutdownResolve;
      const shutdown = new Promise((r) => { shutdownResolve = r; });
      global.__moxieShutdown = () => {
        state.running = false;
        if (shutdownResolve) shutdownResolve();
      };

      if (typeof global.Go === "undefined" && opts.execSrc) {
        (0, eval)(opts.execSrc);
      }
      if (workerURL) {
        global.__moxieSpawn = (entry, startB64) => {
                  const id = nextDomain++;
          let w;
          try { w = new Worker(workerURL); } catch (err) { console.log("worker create failed", String(err)); return id; }
          const mc = new MessageChannel();
          domains.set(id, { worker: w, port: mc.port1 });
          mc.port1.onmessage = (e) => {
            if (e.data && e.data.out !== undefined) {
              (e.data.isErr ? stderr : stdout)(e.data.out);
              return;
            }
            if (e.data && e.data.error) {
              stderr("moxie domain error: " + e.data.error + "\n");
              if (global.__moxieDomainExit) global.__moxieDomainExit(id);
              return;
            }
            if (e.data && e.data.exit) {
                          if (global.__moxieDomainExit) global.__moxieDomainExit(id);
              return;
            }
            if (global.__moxieParentFrame) global.__moxieParentFrame(id, e.data.frame);
            if (global.__moxieWake) global.__moxieWake();
          };
                  w.postMessage({
            init: true,
            execSrc: opts.execSrc,
            wasmB64: opts.wasmB64,
            startB64,
            entry,
            port: mc.port2,
          }, [mc.port2]);
          return id;
        };
        global.__moxieSendFrame = (id, b64) => {
          const d = domains.get(id);
                  if (d) d.port.postMessage({ frame: b64 });
        };
      }

          const stdin = opts.stdin || "";
      let stdinPos = 0;
      global.__moxieRead = (n) => {
        if (stdinPos >= stdin.length) return "";
        const end = Math.min(stdin.length, stdinPos + n);
        const s = stdin.slice(stdinPos, end);
        stdinPos = end;
        return s;
      };

      const go = new global.Go();
      let bytes = opts.wasmBytes;
      if (!bytes && opts.wasmB64) {
        const bin = atob(opts.wasmB64);
        bytes = new Uint8Array(bin.length);
        for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
      }
      if (!bytes && opts.wasmURL) {
        bytes = new Uint8Array(await (await fetch(opts.wasmURL)).arrayBuffer());
      }
      const inst = await WebAssembly.instantiate(bytes, go.importObject);
      try {
        const p = go.run(inst.instance);
        if (p && typeof p.then === "function") {
          await Promise.race([p, new Promise((r) => setTimeout(r, 500))]);
        } else if (opts.wait !== false) {
          await new Promise((r) => setTimeout(r, 200));
        }
      } catch (e) {
        state.code = state.code || 2;
        if (opts.panicToStderr !== false) stderr(String(e) + "\n");
      }
          return {
        code: state.code,
        out: out.join(""),
        err: err.join(""),
        shutdown,
      };
    }
  }

  global.Moxie = Moxie;
})(typeof globalThis !== "undefined" ? globalThis : this);
