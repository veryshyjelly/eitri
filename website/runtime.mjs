// These are local commands for the reader, never requests made by the site.
export const addCase = String.raw`curl -i http://127.0.0.1:6174/tests \
  -H 'Content-Type: application/json' \
  --data '{"input":"2\n","output":"NO\n"}'`;

export function runtimeReference(section, block) {
  return section('cli', 'Choose how to run Eitri.', `
    <p>Check <code>eitri --help</code> first. Older packages may not include these flags.</p>
    ${block('eitri --init python\neitri --problem problem.json --check\neitri --problem problem.json --check --json')}
    <dl>
      <dt>eitri</dt><dd>Listen for Competitive Companion on loopback port 6174. With no default configuration, choose a runnable workspace or an advanced YAML template, then restart. Only one live session can own the port.</dd>
      <dt>--init LANG</dt><dd>Create a workspace for cpp, python, rust or ocaml in an existing directory. No compiler installation, editor launch or file replacement. Use an empty folder. <a href="/get-started/">Install Eitri first →</a></dd>
      <dt>-C, --root DIR · -c, --config FILE</dt><dd>Root selects the workspace. The default config is still ./eitri.yml relative to the launching directory. When initializing, use only --root, not --config.</dd>
      <dt>--problem FILE</dt><dd>Open a saved problem instead of listening. The interactive UI can still create your source and launch your editor. Use <code>-</code> for stdin only with --check.</dd>
      <dt>--check</dt><dd>Run the existing source once. No watcher, listener, editor or source creation. Requires --problem, at least one sample and a non-interactive problem. Exit 0 means all samples passed; otherwise expect a nonzero status.</dd>
      <dt>--json</dt><dd>With --check, get one report on stdout. Read <code>name</code>, overall <code>status</code>, optional <code>error</code> and <code>cases</code>. Each has a one-based <code>case</code>, <code>status</code>, <code>seconds</code> and optionally <code>memoryKiB</code> and <code>detail</code>. Setup errors can produce stderr alone; check the exit code too.</dd>
      <dt>-l, --vertical · -d, --debug · -v, --version</dt><dd>Stack the panes, enable debug logging or print the version, respectively.</dd>
    </dl>`)
    + section('http-tests', 'Add a case to a live problem.', `
    <p>Start <code>eitri</code> and load a problem first. From a second terminal, send <strong>one case per request</strong> to <code>POST http://127.0.0.1:6174/tests</code>. Both <code>input</code> and <code>output</code> are required strings; empty strings are valid. Output means the expected answer.</p>
    ${block(addCase, 'Shell · Watermelon boundary case')}
    <p>Expect <code>201 {"added":true}</code> after the TUI installs the case. Adding cancels any active run and resets the verdict to NA. Press <kbd>r</kbd> to run again. Cases live in memory until discarded; <kbd>s</kbd> saves a snapshot. Offline sessions have no HTTP server.</p>
    <div class="table-scroll"><table><thead><tr><th>Status</th><th>What to do</th></tr></thead><tbody>
      <tr><th>400</th><td>Send one valid JSON object with both strings.</td></tr>
      <tr><th>403</th><td>Use a local client and a loopback host, not a web page.</td></tr>
      <tr><th>405</th><td>Use POST.</td></tr>
      <tr><th>409</th><td>Load a problem before adding cases.</td></tr>
      <tr><th>413</th><td>Keep the request and compact problem snapshot within 4 MiB each, and the problem within 1,000 cases.</td></tr>
      <tr><th>503</th><td>Shutdown or a five-second processing timeout. Requests that expire before processing do not add a case. Check the case list before retrying.</td></tr>
    </tbody></table></div>
    <p>This is a local convenience API, not authentication. Trust the other processes and extensions on your computer. The website never sends these requests.</p>`);
}

export const sessionGuide = `
  <p>Loading another problem keeps the latest 20 deliveries in memory, including your added cases. Use <kbd>[</kbd> and <kbd>]</kbd> to move between problems. Switching cancels obsolete work; run again for a fresh verdict.</p>
  <dl>
    <dt>Find the failing sample</dt><dd>Press <kbd>d</kbd> repeatedly to visit failures. Wrong answers show the first different line and column. Compilation errors, timeouts and crashes bring up the error pane. Use Tab to move through cases, or <kbd>?</kbd> for all keys.</dd>
    <dt>Keep the counterexample</dt><dd>Use <kbd>a</kbd> to enter input and expected output, or <a href="/reference/#http-tests">send a case from a script</a>. Press <kbd>r</kbd> to run. Save the problem with <kbd>s</kbd> before quitting or eviction.</dd>
    <dt>Come back tomorrow</dt><dd>Snapshots in <code>.eitri/</code> contain metadata and expected answers, not code or verdicts. Each save creates a new file. Keep your source, config and libraries too: replay uses the current workspace. Give the printed path to <a href="/reference/#cli">--problem</a>.</dd>
  </dl>`;
