import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {extraCase,evaluateRule} from '../practice.js';
import {snapshot} from '../practice.mjs';

const page = readFileSync(new URL('../dist/practice/index.html', import.meta.url),'utf8');
test('static practice guide includes all four starter commands and the CLI snapshot', () => {
  for (const lang of ['cpp','python','rust','ocaml']) assert.ok(page.includes(`eitri --init ${lang}`));
  assert.equal(readFileSync(new URL('../dist/watermelon.json',import.meta.url),'utf8'),snapshot);
  assert.deepEqual(JSON.parse(page.match(/id="snapshot">(.*?)<\/script>/)[1]),JSON.parse(snapshot));
  assert.match(page,/expected 'N', got 'Y'/);
  assert.ok(page.includes('eitri --problem practice.json --check --json'));
});

test('the two rules differ only on weight 2; downloads match an exhaustive split search', () => {
  for(let w=1;w<=100;w++) {
    let possible = false;
    for(let left=2;left<w;left+=2) if((w-left)%2===0) possible=true;
    const expected = possible ? 'YES' : 'NO';
    assert.equal(evaluateRule(w,true),expected);
    assert.equal(evaluateRule(w,false)===expected,w!==2);
    assert.deepEqual(extraCase(w),{input:`${w}\n`,output:`${expected}\n`});
  }
  for(const w of [0,1.5,101,NaN,Infinity,'8']) assert.equal(extraCase(w),null);
});
