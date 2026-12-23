const languages = ['cpp','python','rust','ocaml'];
const platforms = ['linux','macos','windows'];

export function selection(search) {
  const p = new URLSearchParams(search);
  const lang = p.get('lang'), os = p.get('os');
  return {lang:languages.includes(lang) ? lang : 'cpp', os:platforms.includes(os) ? os : 'linux'};
}

// Old no-script links point at a specific static article, with a zero-based id.
// Shared query links use the same one-based numbering visitors see in the guide.
export function guideState({search,hash}) {
  const match = /^#([a-z]+)-([a-z]+)(?:-([0-6]))?$/.exec(hash);
  if (match && languages.includes(match[1]) && platforms.includes(match[2])) {
    return {lang:match[1],os:match[2],step:Number(match[3] || 0),all:false};
  }
  const params = new URLSearchParams(search);
  const step = params.get('step');
  return {...selection(search),step:/^[1-7]$/.test(step) ? Number(step)-1 : 0,all:params.get('view')==='all'};
}

export function guideURL(href,{lang,os,step,all}) {
  const url = new URL(href);
  url.hash = '';
  url.searchParams.set('lang',lang);
  url.searchParams.set('os',os);
  url.searchParams.set('step',String(step+1));
  if (all) url.searchParams.set('view','all');
  else url.searchParams.delete('view');
  return url;
}
