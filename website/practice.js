import {selection} from './selection.js';

export function extraCase(weight) {
  if (!Number.isInteger(weight) || weight < 1 || weight > 100) return null;
  const valid = weight >= 4 && weight % 2 === 0;
  return {input:`${weight}\n`, output: valid ? 'YES\n' : 'NO\n'};
}

export function withExtraCase(problem,weight) {
  const sample = extraCase(weight);
  return sample && {...problem,tests:[...problem.tests,sample]};
}

export function evaluateRule(weight, fixed) {
  return weight % 2 === 0 && (!fixed || weight > 2) ? 'YES' : 'NO';
}

function setup() {
  const byId = id => document.getElementById(id);
  const problem = JSON.parse(byId('snapshot').textContent);
  const rules = byId('rules');
  const rows = [...document.querySelectorAll('[data-case]')];
  function compare() {
    const fixed = rules.querySelector(':checked').value === 'fixed';
    let count = 0;
    rows.forEach((row,i) => {
      const got = evaluateRule(Number(row.dataset.case),fixed);
      const pass = got === problem.tests[i].output.trim();
      row.classList.toggle('miss', !pass);
      row.cells[2].textContent = got;
      row.cells[3].textContent = pass ? '✓ AC' : '× WA';
      if (pass) count++;
    });
    byId('score').textContent = `${count}/${rows.length} AC`;
    byId('diagnosis').textContent = fixed ? 'All three pass. The smallest split is 2 + 2.' : "#2 · line 1, column 1: expected 'N', got 'Y'";
  }
  rules.hidden = false;
  rules.addEventListener('change',compare);
  compare();

  const starter = byId('starter');
  function selectLanguage() {
    const {lang,os} = selection(location.search);
    starter.value = lang;
    for (const item of document.querySelectorAll('[data-starter]')) item.hidden = item.dataset.starter !== lang;
    byId('live-link').href = `/get-started/?lang=${lang}&os=${os}`;
  }
  byId('choose-starter').hidden = false;
  starter.addEventListener('change', () => {
    const url = new URL(location.href);
    url.searchParams.set('lang', starter.value);
    history.pushState({},'',url);
    selectLanguage();
  });
  window.addEventListener('popstate',selectLanguage);
  selectLanguage();

  const weight = byId('weight');
  const download = byId('download');
  function build() {
    const w = weight.valueAsNumber;
    const sample = extraCase(w);
    if (download.hasAttribute('href')) URL.revokeObjectURL(download.href);
    download.removeAttribute('href');
    download.hidden = !sample;
    if (!sample) {
      byId('answer').textContent = 'Choose a whole number from 1 to 100.';
      return;
    }
    const duplicate = problem.tests.some(test => test.input === sample.input);
    const explanation = sample.output === 'YES\n' ? `2 + ${w-2} works.` : 'No positive even split.';
    byId('answer').textContent = `Expected: ${sample.output.trim()} · ${explanation}${duplicate ? ' Repeats an existing case.' : ''}`;
    const data = withExtraCase(problem,w);
    download.href = URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:'application/json'}));
  }
  if (URL.createObjectURL) {
    build();
    byId('builder').hidden = false;
    weight.addEventListener('input',build);
  }
}

if (typeof document !== 'undefined') setup();
