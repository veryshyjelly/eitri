import {execFileSync} from 'node:child_process';
import {withExtraCase} from '../practice.js';
import {readFileSync,mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {languages,compiler} from '../content.mjs';
import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
process.chdir(fileURLToPath(new URL('../../',import.meta.url)));
execFileSync('go',['run','website/tests/validate.go'],{stdio:'inherit'});
for(const [lang,l] of Object.entries(languages)){
 const dir=mkdtempSync(join(tmpdir(),'eitri-example-'));
 try {
  const c=compiler(lang,process.platform==='win32'?'windows':'macos');
  writeFileSync(join(dir,c.source),l.code);
  if(c.compile)execFileSync(c.compile,c.args,{cwd:dir,timeout:30000});
  const cmd=lang==='python'?(process.platform==='win32'?'python':'python3'):join(dir,process.platform==='win32'?'solution.exe':'solution');
  for(const [input,expected] of [['8\n','YES'],['2\n','NO'],['3\n','NO'],['4\n','YES']]){
   const actual=execFileSync(cmd,lang==='python'?[c.source]:[],{input,cwd:dir,timeout:3000,encoding:'utf8'}).trim();
   assert.equal(actual,expected,`${lang} input ${input}`);
  }
  console.log(`${l.name}: sample and three boundary cases pass (${process.platform}).`);
 }finally{rmSync(dir,{recursive:true,force:true})}
}

// Follow the practice page through --init, the buggy edit and a downloaded case.
// Judge in a disposable workspace with the real executable, never in the browser.
const root = mkdtempSync(join(tmpdir(),'eitri-practice-'));
try {
  const binary = join(root,process.platform==='win32'?'eitri.exe':'eitri');
  execFileSync('go',['build','-o',binary,'.']);
  const run = (...args) => execFileSync(binary,args,{cwd:root,encoding:'utf8',timeout:30000});
  run('--init','python');
  assert.match(run('--problem','problem.json','--check'),/^AC · A\. Watermelon/);
  const original = readFileSync(join(root,'4-A.py'),'utf8');
  writeFileSync(join(root,'4-A.py'),'print("YES" if int(input()) % 2 == 0 else "NO")\n');
  assert.throws(()=>run('--problem','problem.json','--check'), error=>{
    assert.equal(error.status,1);
    assert.match(error.stdout,/#2\s+WA.*line 1, column 1: expected 'N', got 'Y'/);
    return true;
  });
  writeFileSync(join(root,'4-A.py'),original);
  const problem = JSON.parse(readFileSync('website/dist/watermelon.json','utf8'));
  writeFileSync(join(root,'practice.json'),JSON.stringify(withExtraCase(problem,4)));
  const report = JSON.parse(run('--problem','practice.json','--check','--json'));
  assert.equal(report.status,'AC');
  assert.equal(report.cases.length,4);
  console.log('Practice: real CLI passed starter → wrong answer → diagnosis → four-case replay.');
} finally { rmSync(root,{recursive:true,force:true}); }
