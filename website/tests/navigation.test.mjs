import {test} from 'node:test';
import assert from 'node:assert/strict';
import {guideState,guideURL} from '../selection.js';
import {find} from '../finder.js';
import {languages,platforms} from '../content.mjs';

test('each static article and both shared views restore the same setup step',()=>{
  const base = 'https://example.test/get-started/?other=keep';
  for (const lang of Object.keys(languages)) for (const os of Object.keys(platforms)) {
    for(let step=0;step<7;step++) {
      const old = new URL(`${base}#${lang}-${os}-${step}`);
      const expected = {lang,os,step,all:false};
      assert.deepEqual(guideState(old),expected);
      for(const all of [true,false]) {
        const url = guideURL(old.href,{...expected,all});
        assert.equal(url.searchParams.get('other'),'keep');
        assert.equal(url.searchParams.get('step'),String(step+1));
        assert.deepEqual(guideState(url),{...expected,all});
      }
    }
  }
  assert.deepEqual(guideState(new URL(`${base}&step=8&os=macos#bad-linux-8`)),{lang:'cpp',os:'macos',step:0,all:false});
});

test('in-page search accepts multiple words and literal punctuation',()=>{
  const entries = [{text:'filename.rules[].template'},{text:'compiler.run command'},{text:'--json --check'}];
  assert.deepEqual(find(entries,' TEMPLATE [] '),[entries[0]]);
  assert.deepEqual(find(entries,'command run'),[entries[1]]);
  assert.deepEqual(find(entries,'--json'),[entries[2]]);
  assert.deepEqual(find(entries,'['),[entries[0]]);
});
