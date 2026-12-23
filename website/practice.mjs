import {readFileSync} from 'node:fs';
import {languages} from './content.mjs';

const read = name => readFileSync(new URL(`../examples/watermelon/${name}`, import.meta.url), 'utf8');
export const snapshot = read('problem.json');
const problem = JSON.parse(snapshot);

// The same snapshot and sources are embedded in the CLI. No browser runner.
function starter(block, lang, {name,ext,tool}) {
  const file = `4-A.${ext}`;
  const requirement = lang==='python' ? 'Python 3 (python3, or python on Windows)' : `${name} (${tool})`;
  return `<article data-starter="${lang}">
    <h3>${name}</h3><p>Install ${requirement}. Start in an empty folder, then run:</p>
    ${block(`eitri --init ${lang}\neitri --problem problem.json --check`)}
    <p>Look for <strong>AC · A. Watermelon</strong> and three passing cases. Alongside <code>eitri.yml</code> and <code>problem.json</code> you’ll find a blank <code>base.${ext}</code> for future problems and a working <code>${file}</code>.</p>
    <details><summary>See the starter · ${file}</summary>${block(read(file),file)}</details>
    <p><strong>Break it on purpose.</strong> In <code>${file}</code>, remove the minimum-weight check so the condition tests only evenness. Keep this file open.</p>
  </article>`;
}

export function practice(block) {
  return `<main id="main" class="practice wrap">
    <section class="experiment" id="boundary">
      <div>
        <p class="eyebrow">PRACTICE / CODEFORCES 4A</p>
        <h1>8 kg passes.<br><span>2 kg fails.</span></h1>
        <p class="lead">Can you split a watermelon into two pieces with positive, even weights?</p>
        <p>Checking for an even total passes the sample. But at 2&nbsp;kg you’d need a piece that weighs nothing. Try the second rule to fix it.</p>
        <a class="button primary" href="#workspace">Try it in your terminal ↓</a>
        <p class="lab-note"><a href="${problem.url}">Read the problem ↗</a> · No extension needed</p>
      </div>
      <div class="bench" id="bench">
        <div class="bench-label"><span>4-A / rule preview</span><strong id="score">2/3 AC</strong></div>
        <fieldset hidden id="rules"><legend>Accept a weight if it’s…</legend>
          <label><input type="radio" name="rule" value="even" checked>Even</label>
          <label><input type="radio" name="rule" value="fixed">Even and at least 4</label>
        </fieldset>
        <table><caption class="lab-note">Practice cases · illustrative, not live judging</caption>
          <thead><tr><th>kg</th><th>Want</th><th>Got</th><th>Case</th></tr></thead>
          <tbody>${problem.tests.map(({input,output})=>{
            const got = Number(input)%2===0 ? 'YES' : 'NO';
            const failed = got!==output.trim();
            return `<tr data-case="${Number(input)}" class="${failed?'miss':''}"><th scope="row">${Number(input)}</th><td>${output.trim()}</td><td>${got}</td><td>${failed?'× WA':'✓ AC'}</td></tr>`;
          }).join('')}</tbody></table>
        <p id="diagnosis" role="status">#2 · line 1, column 1: expected 'N', got 'Y'</p>
        <noscript><p>Require an even weight of at least 4. Then all three cases pass.</p></noscript>
      </div>
    </section>
    <nav class="practice-nav" aria-label="Practice steps"><a href="#workspace">01 Start</a><a href="#diagnose">02 Diagnose</a><a href="#replay">03 Replay</a></nav>
    <section id="workspace" class="lab-step">
      <div><p class="eyebrow">01 / SETUP</p><h2>Start with a passing run.</h2>
      <p>Run <code>eitri --help</code>. You need a build with <code>--init</code> and <code>--problem</code>.</p>
      <details><summary>Missing those flags?</summary><p>Older packages may not include them. With Go 1.25.11+ in a checkout containing the new flags, run <code>go install .</code> and put the Go bin directory on PATH. Check <code>eitri --help</code> again.</p><a href="/get-started/">Or use the live guide →</a></details></div>
      <div><label id="choose-starter" hidden>Starter <select id="starter">${Object.entries(languages).map(([key,l])=>`<option value="${key}">${l.name}</option>`).join('')}</select></label>
        ${Object.entries(languages).map(([key,l])=>starter(block,key,l)).join('')}
      </div>
    </section>
    <section id="diagnose" class="lab-step">
      <div><p class="eyebrow">02 / DEBUG</p><h2>Follow the first mismatch.</h2><p>Open the same problem in the terminal UI. No server, browser or login.</p></div>
      <div>${block('eitri --problem problem.json')}
        <ol class="steps-list"><li><kbd>r</kbd> Run the edited solution. Case 2 gets <strong>WA</strong>.</li>
        <li><kbd>d</kbd> Jump to the failure. Expected <code>NO</code>, got <code>YES</code>. The first character differs.</li>
        <li>Restore the minimum weight check and save. After the rerun, look for <strong>AC</strong>. Press <kbd>r</kbd> if needed.</li>
        <li><kbd>a</kbd> Add input <code>4</code> with expected output <code>YES</code>. This catches a fix that accidentally rejects the smallest valid weight.</li>
        <li><kbd>r</kbd> Test all four. <kbd>s</kbd> Save the cases, note the path under <code>.eitri/</code>, then <kbd>q</kbd> quit.</li></ol>
        <a href="/handbook/#session">Contest navigation and saved cases →</a>
      </div>
    </section>
    <section id="replay" class="lab-step">
      <div><p class="eyebrow">03 / REGRESSION</p><h2>Take a case with you.</h2>
        <p>Use your saved snapshot or make a four-case file here. Keep the file in your practice workspace.</p>
        <a href="/reference/#cli">CLI and JSON reference →</a></div>
      <div>
        <div id="builder" hidden>
          <label for="weight">Extra weight (1–100 kg)</label>
          <input type="number" id="weight" value="4" min="1" max="100" required>
          <p id="answer" role="status"></p>
          <a class="button secondary" id="download" download="practice.json">Download practice.json ↓</a>
        </div>
        <details><summary>Prefer the original three cases?</summary><p><a href="/watermelon.json" download="problem.json">Download problem.json</a> or copy it below. Use that filename in the check command.</p>${block(snapshot,'problem.json')}</details>
        <p>Use the downloaded file or substitute the path printed by <kbd>s</kbd>. The checker runs your current source against those expected answers.</p>
        ${block('eitri --problem practice.json --check --json')}
        <p>Look for <code>"status":"AC"</code> and one result per case. A nonzero exit signals failure, so the same command can guard a change in CI.</p>
        <a href="/get-started/" id="live-link">Next: receive a live problem →</a>
      </div>
    </section>
    <script type="application/json" id="snapshot">${JSON.stringify(problem).replaceAll('<','\\u003c')}</script>
    <script type="module" src="/practice.js"></script>
  </main>`;
}
