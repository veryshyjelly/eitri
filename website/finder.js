// Match plain words, never a user-provided regular expression. Keep all content
// visible underneath so that links, browser find and no-script navigation work.
export function find(entries,query) {
  const words = query.toLowerCase().trim().split(/\s+/);
  return entries.filter(({text})=>words.every(word=>text.includes(word)));
}

function setup() {
  const box = document.querySelector('#finder');
  const input = box.querySelector('input');
  const results = box.querySelector('ul');
  const status = box.querySelector('[role=status]');
  const entries = [...document.querySelectorAll('.doc-section,.reference-entry')].map(section=>{
    const title = section.querySelector('h2,h3').textContent;
    const text = section.querySelector('.reference-entry') ? title : section.textContent;
    return {id:section.id,title,text:text.toLowerCase()};
  });
  function render() {
    const query = input.value.trim();
    results.replaceChildren();
    status.textContent = '';
    if (!query) return;
    const matches = find(entries,query);
    status.textContent = matches.length ? `${matches.length} ${matches.length===1?'match':'matches'}` : 'No matches. Try a shorter phrase.';
    for (const item of matches) {
      const row = document.createElement('li');
      const link = document.createElement('a');
      link.href = '#'+item.id;
      link.textContent = item.title;
      row.append(link);
      results.append(row);
    }
  }
  input.addEventListener('input',render);
  input.addEventListener('keydown',event=>{
    if (event.key==='Enter') results.querySelector('a')?.click();
  });
  box.hidden = false;
  render();
}
if (typeof document !== 'undefined') setup();
