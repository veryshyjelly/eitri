import {guideState, guideURL} from './selection.js';

const byId = id => document.getElementById(id);
const language = byId('lang'), platform = byId('os');
const previous = byId('previous'), next = byId('next'), toggle = byId('show-all');
const variants = document.querySelectorAll('.variant');
const steps = document.querySelectorAll('[data-go]');

document.documentElement.classList.add('enhanced');
for (const el of document.querySelectorAll('.guide-controls,.step-nav,.step-actions')) el.hidden=false;

function render(focus=false) {
  const {lang,os,step,all} = guideState(location);
  language.value = lang;
  platform.value = os;
  byId('practice-link').href = `/practice/?lang=${lang}&os=${os}`;
  for (const variant of variants) {
    variant.hidden = variant.id !== `${lang}-${os}`;
    for (const article of variant.querySelectorAll('.step')) {
      article.hidden = !all && Number(article.dataset.step)!==step;
    }
  }
  for (const button of steps) {
    if (Number(button.dataset.go)===step) button.setAttribute('aria-current','step');
    else button.removeAttribute('aria-current');
  }
  previous.disabled = step===0;
  next.disabled = step===steps.length-1;
  byId('step-count').textContent = all ? `All ${steps.length} steps` : `${step+1} / ${steps.length}`;
  previous.hidden = next.hidden = all;
  toggle.textContent = all ? 'One step at a time' : 'Show all steps';
  toggle.setAttribute('aria-pressed',String(all));
  if (focus) {
    const heading = byId(`${lang}-${os}-${step}`).querySelector('h2');
    heading.focus({preventScroll:true});
    heading.scrollIntoView({block:'start'});
  }
}

function navigate(changes,focus=false) {
  const state = {...guideState(location),...changes};
  const url = guideURL(location.href,state);
  if (url.href!==location.href) history.pushState({},'',url);
  render(focus);
}

language.addEventListener('change',()=>navigate({lang:language.value}));
platform.addEventListener('change',()=>navigate({os:platform.value}));
previous.addEventListener('click',()=>navigate({step:guideState(location).step-1},true));
next.addEventListener('click',()=>navigate({step:guideState(location).step+1},true));
for (const button of steps) button.addEventListener('click',()=>navigate({step:Number(button.dataset.go)},true));
toggle.addEventListener('click',()=>navigate({all:!guideState(location).all}));
window.addEventListener('popstate',()=>render());
render();
