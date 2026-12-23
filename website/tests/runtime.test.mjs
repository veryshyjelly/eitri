import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {addCase} from '../runtime.mjs';

const page = route => readFileSync(new URL(`../dist/${route}/index.html`, import.meta.url),'utf8');
test('runtime guides link to the CLI and one-case HTTP contract', () => {
  const reference = page('reference');
  for (const anchor of ['cli','http-tests']) {
    assert.ok(page('handbook').includes(`href="/reference/#${anchor}"`));
    assert.ok(reference.includes(`href="#${anchor}"`));
    assert.ok(reference.includes(`id="${anchor}"`));
  }
  const http = reference.split('id="http-tests"')[1].split('</section>')[0];
  for (const status of [201,400,403,405,409,413,503]) assert.ok(http.includes(`${status}`));
  assert.ok(http.includes(addCase.replaceAll('"','&quot;')));
  assert.deepEqual(JSON.parse(addCase.split("--data '")[1].slice(0,-1)), {input:'2\n',output:'NO\n'});
});
