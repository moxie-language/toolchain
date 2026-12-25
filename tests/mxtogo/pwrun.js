// Run a transpiled Moxie wasm module in Chromium through Playwright using the
// standard Moxie shim. Combined stdout+stderr is written to stdout in program
// order.
const fs = require("fs");
const path = require("path");
const { chromium } = require(process.env.PW || "/home/mleku/mxc-builds/pw/node_modules/playwright");

(async () => {
  const wasmB64 = fs.readFileSync(process.argv[2]).toString("base64");
  const execSrc = fs.readFileSync(process.argv[3], "utf8");
  const shimSrc = fs.readFileSync(path.join(__dirname, "moxie.js"), "utf8");
  const stdin = process.argv[4] ? fs.readFileSync(process.argv[4], "utf8") : "";
  // argv for the wasm program, comma separated: a page has no command line, so
  // the runner is the only place these can come from (os.Args reads them).
  const argv = process.argv[5] ? String(process.argv[5]).split(",") : [];
  const browser = await chromium.launch({
    executablePath: process.env.CHROME || undefined,
    args: ["--no-sandbox"],
  });
  const page = await browser.newPage();
  page.on("console", (m) => process.stderr.write("console: " + m.text() + "\n"));
  page.on("pageerror", (e) => process.stderr.write("pageerror: " + String(e) + "\n"));
  await page.setContent("<!doctype html><html><body></body></html>");
  await page.addScriptTag({ content: shimSrc });
  const res = await page.evaluate(async ({ wasmB64, execSrc, stdin, argv }) => {
    window.__chunks = [];
    window.__moxieArgv = argv;
    window.__err = "";
    try {
      const h = await Moxie.start({
        execSrc,
        wasmB64,
        stdin,
        stdout: (s) => window.__chunks.push(s),
        stderr: (s) => window.__chunks.push(s),
      });
      return { out: window.__chunks.join(""), code: h.code, err: "" };
    } catch (e) {
      return { out: window.__chunks.join(""), code: 2, err: String(e) };
    }
  }, { wasmB64, execSrc, stdin, argv });
  if (res.err) process.stderr.write("evaluate error: " + res.err + "\n");
  await browser.close();
  process.stdout.write(res.out);
  process.exit(res.code);
})().catch((e) => {
  process.stderr.write(String(e) + "\n");
  process.exit(1);
});
