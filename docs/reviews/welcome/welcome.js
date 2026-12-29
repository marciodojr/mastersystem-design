'use strict';
const $ = id => document.getElementById(id);
const frame=$('frame'), panel=$('panel'), app=$('app');
const site='https://aprendihoje.com.br/mastersystem-design/';
// Shipped with the app. Welcome never checks for updates on startup.
const release={version:'v1.24.0',name:'Escape the Red Suns',date:'29 December 2026'};
const paths = {
  tag:'M3 4v8l9 9 9-9-9-9H4a1 1 0 0 0-1 1z M8 7a1 1 0 1 0 0 2 1 1 0 1 0 0-2',
  file:'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zm0 0v6h6M12 11v7m-3.5-3.5h7',
  folder:'M2 18V5a2 2 0 0 1 2-2h5l3 3h6a2 2 0 0 1 2 2v2M2 18l3-7a2 2 0 0 1 2-1h14a1 1 0 0 1 1 1.5L19 19a2 2 0 0 1-2 1H4a2 2 0 0 1-2-2z',
  arrow:'M4 12h16m-6-6 6 6-6 6', right:'m9 5 7 7-7 7',
  book:'M12 6C9 4 5 4 2 5v14c3-1 7-1 10 1 3-2 7-2 10-1V5c-3-1-7-1-10 1v14',
  out:'M6 18 18 6M6 6h12v12', quit:'M12 2v9m-6-6a9 9 0 1 0 12 0',
  close:'M6 6l12 12m0-12L6 18', back:'M20 12H4m6-6-6 6 6 6',
  copy:'M9 9h12v12H9zM15 5V3H3v12h2', clock:'M3 5v5h5M3 10a9 9 0 1 1 2 8M12 7v5l3 2',
  more:'M5 11a1 1 0 1 0 0 2 1 1 0 0 0 0-2zm7 0a1 1 0 1 0 0 2 1 1 0 0 0 0-2zm7 0a1 1 0 1 0 0 2 1 1 0 0 0 0-2z'
};
const icon = key => '<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="'+paths[key]+'"/></svg>';
const button = (cmd,caption,css='') => '<button data-do="'+cmd+'" class="'+css+'">'+caption+'</button>';
const external = (url,text,css='') => '<a href="'+new URL(url,site).href+'" target="_blank" rel="noopener" class="'+css+'">'+text+icon('out')+'</a>';
const escapeText = s => s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;');
const art = (name,color) => '<span class="art" style="--tile:'+color+'"><canvas width="17" height="17" data-art="'+name+'" aria-hidden="true"></canvas></span>';
function paint() {
  frame.querySelectorAll('[data-art]').forEach(el=>{
    illustrate(el,el.dataset.art);
    el.removeAttribute('data-art');
  });
}
const examples = [
  ['Star Patrol','~/Games','ship','#292852'],
  ['Mosswood','~/Games','leaf','#173b38'],
  ['Crystal Caverns','~/Projects','gem','#16314c'],
  ['Tiny Kingdom','~/Games','crown','#422735'],
  ['Moon Hopper','~/Projects/Arcade','rocket','#222d52'],
  ['Star Patrol','~/Archive/Prototypes','ship','#343059',true]
];
const lessons=['Palettes','Tiles','Maps','Sprites and animations','Entities','Sounds','The route home in Go'];
const lessonURLs=['01-palettes','02-tiles','03-maps','04-sprites-and-animations','05-entities','06-sounds','from-editor-to-go'];
const guides=[
  ['tiles','#283c37','Draw a tile','Paint an 8 × 8 pattern with a palette.',1,
   ['Open Practice with the two palettes from Lesson 1.','In Tiles, select a tile and choose a color.','Paint on the grid and save the project.']],
  ['sprite','#183c43','Animate a sprite','Turn two poses into a walk cycle.',3,
   ['Use Practice with the maps from Lesson 3.','In Sprites, make the Stride A and Stride B poses from the Crew groups.','Select both poses in Animations, add a sequence and preview the walk.']],
  ['sound','#322952','Create a sound effect','Build a warning beep on the timeline.',5,
   ['Open the Lesson 5 result in Practice.','Select Sound → Editor. Try the starter tone with Space.','Create two pulses with a silent step in between.']]
];
let recent, course, current, dirty, draft, focusOrigin, back, accept, picker, pending;
let compare=false;
const join = p => p[1]+'/'+p[0];
function projectRow(p,n) {
  return '<button class="project" data-do="project:'+n+'" title="'+escapeText(join(p))+'">'+art(p[2],p[3])+
    '<span class="meta"><strong>'+escapeText(p[0])+'</strong><small>'+escapeText(join(p))+'</small></span>'+icon('right')+'</button>';
}
function render() {
  $('start').innerHTML=button('new',icon('file')+'New project','primary')+button('open',icon('folder')+'Open project','secondary');
  $('all').hidden=recent.length<=4;
  $('all').innerHTML='View all'+icon('arrow');
  $('recents').innerHTML=recent.length?recent.slice(0,4).map(projectRow).join(''):
    '<div class="empty">'+art('empty','#203248')+'<b>No recent projects yet</b><p>Create or open a project to find it here next time.</p></div>';
  $('courseActions').innerHTML=course?
    button('practice','Open Practice'+icon('arrow'))+'<button data-do="tools" class="extra" title="Imports, checkpoints and course setup" aria-label="Course options">'+icon('more')+'</button>':
    button('setup','Set up Red Suns'+icon('arrow'));
  $('guides').innerHTML=guides.map(([tile,color,title,detail],i)=>
    button('guide:'+i,art(tile,color)+'<span class="meta"><strong>'+title+'</strong><small>'+detail+'</small></span>'+icon('right'),'row')).join('');
  $('help').innerHTML=current?
    button('return',icon('back')+'<span title="'+escapeText(join(current))+'">Return to '+escapeText(current[0])+'</span>'+(dirty?' •':''))+button('copy',icon('copy')+'Save a project copy'):
    '<span class="keys"><kbd>↑</kbd><kbd>↓</kbd> Navigate</span><span class="keys"><kbd>Enter</kbd> Select</span><span class="keys"><kbd>Esc</kbd> Quit</span>';
  $('utilities').innerHTML=external('index.html',icon('book')+'Documentation')+(current?'':button('quit',icon('quit')+'Quit'));
  paint();
}
function closePanel() {
  panel.close(); app.inert=false;
  if(focusOrigin?.isConnected) focusOrigin.focus({preventScroll:true});
  focusOrigin=null;
  back=accept=null;
}
function dialog(title,content,actions='',cancel=closePanel,confirm=null) {
  if(!panel.open) focusOrigin=document.activeElement;
  back=cancel;accept=confirm;
  panel.innerHTML='<button class="close" data-do="cancel" aria-label="Back">'+icon('close')+'</button><h2 id="title">'+escapeText(title)+'</h2>'+
    content+(actions?'<div class="actions">'+actions+'</div>':'');
  app.inert=true;
  if(!panel.open) panel.show();
  panel.scrollTop=0; paint();
  const field=panel.querySelector('input');
  (field || panel.querySelector('button:not(.close),a') || panel.querySelector('button')).focus({preventScroll:true});
  if(field) field.select();
}
const action=(cmd,caption)=>button(cmd,caption,'primary');
const cancel=()=>button('cancel','Cancel','option');
function reset() {
  closePanel();
  const mode=$('sample').value;
  current=course=null;dirty=false;draft=picker=pending=null;
  recent=mode==='first'?[]:examples.slice();
  if(mode==='course'||mode==='edits') {
    const root='~/Games/Red Suns';
    course={root,practice:['Practice',root,'rocket','#432538'],imports:['Imports',root,'empty','#22354b']};
    recent.unshift(course.practice,course.imports);
  }
  if(mode==='edits') {current=course.practice;dirty=true;}
  render();
}
function resize(small) {
  frame.classList.toggle('small',small);
  const width=small?848:1160, height=small?620:820;
  const scale=Math.min(1,(innerWidth-20)/width);
  frame.style.transform='scale('+scale+')';
  $('stage').style.width=width*scale+'px';$('stage').style.height=height*scale+'px';
  $('small').setAttribute('aria-pressed',small);$('wide').setAttribute('aria-pressed',!small);
  if(compare) $('baseline').src='images/before-'+width+'.png';
}
function showMode(old) {
  closePanel();
  compare=old;
  $('baseline').hidden=!old;app.hidden=old;
  $('sample').disabled=old;$('reset').disabled=old;
  $('after').setAttribute('aria-pressed',!old);$('before').setAttribute('aria-pressed',old);
  $('note').textContent=old?'Released v1.24.0 on first launch. Switch to Proposal to try the design.':
    'Try the buttons and arrow keys. Projects and folder choices are simulated. Links marked ↗ open in your browser.';
  resize(frame.classList.contains('small'));
}
$('wide').onclick=()=>resize(false); $('small').onclick=()=>resize(true);
$('before').onclick=()=>showMode(true); $('after').onclick=()=>showMode(false);
$('sample').onchange=reset; $('reset').onclick=reset;
window.onresize=()=>resize(frame.classList.contains('small'));
$('release').innerHTML='<b>'+icon('tag')+release.version+'</b>'+release.name+'<span>What’s new '+icon('arrow')+'</span>';
wordmark($('logo'));reset();resize(innerWidth<1050);showMode(false);
if(new URLSearchParams(location.search).get('view')==='release') showRelease();

// Review fixtures only. No project files, network requests or settings writes.
const choice=(cmd,label,symbol='folder') => button(cmd,icon(symbol)+label,'choice');
const practice=(root,name)=>[name,root,'rocket','#432538'];
function remember(project) {
  recent=[project,...recent.filter(p=>join(p)!==join(project))].slice(0,12);
}
function opened(project,source) {
  current=project; dirty=false; remember(project);
  render();
  dialog('Project opened', '<p><b>'+escapeText(project[0])+'</b><br>'+escapeText(join(project))+'</p><p>'+source+
    ' This preview stops at the handoff to the editor.</p>',action('done','Back to Welcome'));
}
function switchTo(run,stay) {
  if(!dirty) return run();
  pending=run;
  dialog('Discard changes?', '<p>Opening another project will discard unsaved changes in <b>'+escapeText(current[0])+'</b>.</p>',
    button('cancel','Keep editing','secondary')+button('discard','Discard changes','danger'),stay);
}
function choose(p,source,stay=closePanel) {
  if(p[4]) return dialog('Folder unavailable','<p>'+escapeText(join(p))+'</p><p>Check the location or choose another project. Your recent list is unchanged.</p>',cancel()+action('open','Locate folder'),stay);
  if(current && join(p)===join(current)) return returnToProject();
  switchTo(()=>opened(p,source),stay);
}
function returnToProject() {
  dialog('Return to '+current[0],'<p>The editor resumes exactly where you left off.'+
    (dirty?' Your unsaved changes are still here.':'')+'</p>',action('done','Back to Welcome'));
}
function allProjects() {
  dialog('Recent projects','<p>Last opened first. Select a folder to continue.</p>'+recent.map(projectRow).join(''));
}
function newDraft(kind,n=0,parent='~/Games') {
  if(kind==='copy' && dirty) return dialog('Save your work first','<p>Save your edits and finish any drafts before making a project copy.</p>',action('return','Return to project'));
  const name={new:'My project',setup:'Red Suns',recover:'Practice 0'+n,copy:current?.[0]+' copy'}[kind];
  draft={kind,n,parent,name};
  if(kind==='recover') {
    draft.parent=course.root;
    let count=2;
    while(known(draft.parent+'/'+draft.name)) draft.name=name+' ('+(count++)+')';
  }
  form();
}
const known = path => [...recent,...examples, ...(course?[course.practice,course.imports]:[])].some(p=>join(p)===path);
const resume = () => draft.kind==='setup' && course && draft.parent+'/'+draft.name===course.root;
function destination() {
  const target=draft.parent+'/'+draft.name;
  $('target').textContent=target;
  $('confirm').textContent=resume()?'Resume':draft.label;
  $('error').textContent='';
}
function form() {
  const {kind,n,parent,name}=draft;
  const [title,description,label]={
    new:['New project','Start in Tiles with the bundled library and a sample program.','Create project'],
    setup:['Set up Red Suns','Create Practice, Imports and a private Course library. All six checkpoints are included.','Create course'],
    recover:['Recover '+lessons[n-1],'Open the end of Lesson '+n+' as a new Practice project. Earlier copies stay in Recent projects.','Open as new practice'],
    copy:['Save a project copy','Copy the saved artwork and code. Your current project stays open.','Save a copy']
  }[kind];
  draft.label=label;
  dialog(title,'<p>'+description+'</p><label>Project name<input id="name" autocomplete="off" value="'+escapeText(name)+'"></label>'+
    '<div>Parent folder</div><div class="path"><span>'+escapeText(parent)+'</span>'+(kind==='recover'?'':button('browse','Browse','text-link'))+
    '</div><p class="target" id="target"></p><div id="error" role="alert" class="error"></div>',
    cancel()+'<button class="primary" id="confirm" data-do="create"></button>',kind==='recover'?recover:closePanel,create);
  $('name').oninput=e=>{draft.name=e.target.value;destination();};
  destination();
}
function create() {
  const {name,parent,kind}=draft;
  const root=parent+'/'+name;
  if(!name || name.trim()!==name || ['.','..'].includes(name) || /[\\/]/.test(name)) {
    $('error').textContent='Enter one folder name without slashes or surrounding spaces.';return;
  }
  if(resume()) return choose(course.practice,'Continue with your existing Practice copy.',form);
  if(known(root)||course?.root===root||root==='~/Downloads/complete-game') {
    $('error').textContent='That folder already exists. Choose another name.';return;
  }
  const project=[name,parent,'empty','#22354b'];
  if(kind==='copy') {
    remember([name,parent,...current.slice(2)]);render();
    return dialog('Copy saved','<p>'+escapeText(root)+'</p><p>Your original project is still open.</p>',action('done','Back to Welcome'));
  }
  switchTo(()=>{
    if(kind==='setup') {
      course={root,practice:practice(root,'Practice'),imports:[ 'Imports',root,'empty','#22354b' ]};
      return opened(course.practice,'Start in Tiles. Practice and Imports share a private library.');
    }
    if(kind==='recover') {
      course.practice=practice(parent,name);
      return opened(course.practice,'The Practice shortcut now opens this copy.');
    }
    opened(project,'The new project starts in Tiles.');
  },form);
}
const folders=['~/Games','~/Projects','~/Documents','~/Downloads'];
function pickFolder(parent) {
  picker=parent?folders:[['complete-game','~/Downloads','rocket','#432538'],...recent.filter(p=>!p[4] && join(p)!=='~/Downloads/complete-game').slice(0,3)];
  const list=picker.map((p,i)=>choice((parent?'parent:':'pick:')+i,escapeText(parent?p:join(p)))).join('');
  dialog(parent?'Choose parent folder':'Open project','<p>'+(parent?'Choose where to save your project.':'Open a folder containing <b>smsengine.json</b>.')+' These are sample folders.</p>'+list+
    (parent?'':choice('empty','~/Documents/Blank <small>Empty folder</small>')),cancel(),parent?form:closePanel);
}
function recover() {
  dialog('Recover a checkpoint','<p>Select the last lesson you finished. Your current work stays in its own folder.</p>'+
    lessons.slice(0,6).map((l,i)=>choice('recover:'+(i+1),(i+1)+' · '+l,'clock')).join(''),'',tools);
}
function tools() {
  dialog('Red Suns projects','<p>'+escapeText(course.root)+'</p>'+
    choice('practice','Practice <small>'+escapeText(course.practice[0])+'</small>')+choice('imports','Imports')+
    choice('recover','Recover a checkpoint','clock')+choice('setup','Set up Red Suns','file')+choice('lessons','All seven lessons','book'));
}
function walkthrough(index) {
  const [, ,title,detail,lesson,steps]=guides[index];
  dialog(title,'<p>Red Suns · Lesson '+(lesson+1)+'</p><ol>'+steps.map(step=>'<li>'+step+'</li>').join('')+'</ol>'+
    '<p>'+detail+' The complete instructions and recordings are in the online guide.</p>',
    button(course?'tools':'setup',course?'Course options':'Set up Red Suns','secondary')+external(lessonURLs[lesson]+'.html','Read lesson','primary'));
}
function showLessons() {
  dialog('Escape the Red Suns','<p>Escape three planets before the twin suns explode. Open a lesson in your browser or work with the bundled projects offline.</p>'+
    lessons.map((l,i)=>external(lessonURLs[i]+'.html',(i+1)+' · '+l,'choice')).join(''),
    external('tutorials.html','Play first','option')+action(course?'tools':'setup',course?'Course options':'Set up Red Suns'));
}
function showRelease() {
  const url='https://github.com/marciodojr/mastersystem-design/releases/tag/'+release.version;
  dialog('What’s new in '+release.version,
    '<div class="release-summary">'+art('rocket','#40263c')+
      '<div><strong>'+release.name+'</strong><br>Released '+release.date+'</div></div>'+
    '<dl class="highlights">'+
      '<dt>Build a game in seven lessons</dt><dd>The app includes the full asset library, practice projects and six checkpoints. Edit the final route in VS Code and play it in SMS Engine.</dd>'+
      '<dt>Explore maps and entities</dt><dd>Switch maps with tabs, inspect cells without painting and review each actor’s hitbox and placements.</dd>'+
      '<dt>See sound in Piano Roll</dt><dd>Follow pitch changes and silent gaps, then edit the steps in PSG Timeline.</dd>'+
    '</dl>',external(url,'Full release notes','secondary')+external('install.html','Downloads','primary'));
}
function quit() {
  dialog('Quit SMS Engine?', '<p>In this preview, quitting returns you to the first screen.</p>',cancel()+action('done','Quit'));
}
function activate(command) {
  const [key,n]=command.split(':');
  switch(key) {
    case 'release':return showRelease();
    case 'all':return allProjects();
    case 'new':case 'copy':case 'setup':return newDraft(key);
    case 'open':return pickFolder(false);
    case 'browse':return pickFolder(true);
    case 'parent':draft.parent=picker[n];return form();
    case 'empty':return dialog('No project in this folder','<p>Choose a name to create a project inside <b>~/Documents/Blank</b>.</p>',cancel()+action('inside','New project'),()=>pickFolder(false));
    case 'inside':return newDraft('new',0,'~/Documents/Blank');
    case 'pick':return choose(picker[n],'The folder opens in the workspace.',()=>pickFolder(false));
    case 'project':return choose(recent[n],'The last opened folder moves to the top of Recent projects.',panel.open?allProjects:closePanel);
    case 'return':return returnToProject();
    case 'tools':return tools();
    case 'practice':case 'imports':return choose(course[key],key==='practice'?'Continue your current lesson.':'Try an imported asset independently.');
    case 'lessons':return showLessons();
    case 'guide':return walkthrough(Number(n));
    case 'recover':return n?newDraft('recover',Number(n)):recover();
    case 'create':return create();
    case 'discard':return pending();
    case 'cancel':return back();
    case 'done':closePanel();$('start').firstElementChild.focus();return;
    case 'quit':return quit();
  }
}
frame.addEventListener('click',e=>{
  const target=e.target.closest('[data-do]');
  if(target) activate(target.dataset.do);
});
document.addEventListener('keydown',e=>{
  if(compare || e.altKey || e.ctrlKey || e.metaKey || e.target.closest('#review')) return;
  const key=e.key;
  if(key==='Escape') {
    e.preventDefault();
    if(!e.repeat) panel.open?back():current?returnToProject():quit();
    return;
  }
  if(key==='Enter' && e.target.matches('input')) {
    e.preventDefault();if(!e.repeat) accept?.();return;
  }
  if(key==='Enter' && e.repeat) {e.preventDefault();return;}
  if(key==='Enter' && e.target===document.body) {activate('new');return;}
  if(key==='Tab' && !panel.open) return;
  if(!panel.open && ['ArrowUp','ArrowDown','ArrowLeft','ArrowRight'].includes(key) && e.target.closest('main')) {
    const buttons=Array.from(app.querySelectorAll('button:not([hidden]),a'));
    const horizontal=key==='ArrowLeft'||key==='ArrowRight';
    const sign=key==='ArrowUp'||key==='ArrowLeft'?-1:1;
    const start=e.target.getBoundingClientRect();
    let best=Infinity, target;
    for(const b of buttons) {
      const r=b.getBoundingClientRect();
      const dx=(r.left+r.right-start.left-start.right)/2;
      const dy=(r.top+r.bottom-start.top-start.bottom)/2;
      const along=horizontal?dx:dy;
      const across=Math.abs(horizontal?dy:dx);
      const overlap=horizontal?Math.min(r.right,start.right)-Math.max(r.left,start.left):
        Math.min(r.bottom,start.bottom)-Math.max(r.top,start.top);
      if(sign*along<=0 || overlap>1) continue;
      const score=Math.abs(along)+across*(horizontal?1.6:.6);
      if(score<best) {best=score;target=b;}
    }
    e.preventDefault();target?.focus();return;
  }
  if(!['ArrowUp','ArrowDown','ArrowLeft','ArrowRight','Tab'].includes(key)) return;
  if(e.target.matches('input') && ['ArrowLeft','ArrowRight'].includes(key)) return;
  const choices=[...(panel.open?panel:app).querySelectorAll('button:not([hidden]),a,input')];
  const currentIndex=choices.indexOf(e.target);
  const dir=key==='ArrowUp'||key==='ArrowLeft'||e.shiftKey?-1:1;
  const index=currentIndex<0?(dir>0?0:choices.length-1):(currentIndex+dir+choices.length)%choices.length;
  e.preventDefault();choices[index].focus();
});
