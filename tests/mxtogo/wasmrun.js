// Run a transpiled Moxie wasm module and write combined stdout+stderr to
// stdout. __moxieWrite is the JS channel the emitted runtime calls.
const fs = require("fs");
const path = require("path");

const wasmPath = process.argv[2];
const execPath = process.argv[3];
let out = "";
let code = 0;
globalThis.__moxieWrite = (s) => { out += s; };
globalThis.__moxieExit = (c) => { code = c; };
eval(fs.readFileSync(execPath, "utf8"));
const go = new Go();
WebAssembly.instantiate(fs.readFileSync(wasmPath), go.importObject).then((r) => {
  try {
    go.run(r.instance);
  } catch (e) {
    code = 2;
  }
  setTimeout(() => {
    process.stdout.write(out);
    process.exit(code);
  }, 50);
}).catch((e) => {
  process.stderr.write(String(e) + "\n");
  process.exit(1);
});
