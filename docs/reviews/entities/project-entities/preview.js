// Standalone review. Only the three sample definitions have planned placements.
const $ = id => document.getElementById(id);
const paths = {
  preview:'M2 12Q12 -3 22 12Q12 27 2 12ZM16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0',
  hitbox:'M3 8V3H8M16 3H21V8M21 16V21H16M8 21H3V16M12 6V18M6 12H18',
  undo:'M8 3L3 8L8 13M4 8H15a6 6 0 0 1 0 12H8',
  redo:'M16 3L21 8L16 13M20 8H9a6 6 0 0 0 0 12H16',
  grid:'M3 3H21V21H3ZM12 3V21M3 12H21',
  center:'M2 12H7M17 12H22M12 2V7M12 17V22M20 12a8 8 0 1 1-16 0 8 8 0 1 1 16 0',
  play:'M6 4L20 12L6 20Z', pause:'M8 4V20M16 4V20',
  forward:'M19 4V20M5 5L16 12L5 19Z', back:'M5 4V20M19 5L8 12L19 19Z',
  create:'M12 2V22M2 12H22', copy:'M2 7H17V22H2ZM7 2H22V17',
  rename:'M2 22L4 15L17 2Q19 0 23 5L9 20ZM14 5L19 10M4 15L9 20',
  remove:'M2 4H22M8 1H16M5 5V22H19V5M10 9V18M14 9V18',
  save:'M3 3H21V21H3ZM8 3V9H16V3M7 21V14H17V21M13 5V6',
  lock:'M4 10H20V21H4ZM7 10V7a5 5 0 0 1 10 0V10M12 14V17',
  down:'M6 9L12 15L18 9', prev:'M15 6L9 12L15 18', next:'M9 6L15 12L9 18'
};
const icon = name => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="${paths[name]}"/></svg>`;
function tool(name, label, disabled = false, active = null) {
  return `<button class="icon" data-action="${name}" title="${label}" aria-label="${label}"
    ${disabled ? 'disabled' : ''} ${active === null ? '' : 'aria-pressed="'+active+'"'}>${icon(name)}</button>`;
}
function escapeText(text) {
  const span = document.createElement('span');
  span.textContent = text;
  return span.innerHTML.replaceAll('"', '&quot;');
}
const locations = {
  pilot: ['4, 14','4, 20','4, 14'],
  food: ['8, 9','27, 18','27, 8'],
  oxygen: ['25, 9','7, 7','15, 18']
};
const initial = [
  {id:'pilot', name:'Astronaut', kind:'Player', graphic:'Walk'},
  {id:'food', name:'Food', kind:'Pickup', graphic:'Ration', effect:'Score', value:1},
  {id:'oxygen', name:'Oxygen', kind:'Pickup', graphic:'Cylinder', effect:'Coin', value:1}
].map(e => ({...e, x:0, y:0, width:8, height:8}));
const active = () => entities.find(e => e.id === selected);
const dirty = e => !saved[e.id] || Object.keys(e).some(key => e[key] !== saved[e.id][key]);
const clone = value => JSON.parse(JSON.stringify(value));
const compact = () => $('desk').classList.contains('compact');
const camera = () => cameras[selected] ??= {x:0, y:0, zoom:8};
let entities, saved, tabs, selected, undo, redo, cameras, sections, serial;
let frame, grid, playing, edit, drag, scale, origin, tabStart, lastTick, hover;
let starter = false, comparing = false;

function message(text, warning = false) {
  $('status').classList.toggle('warning', warning);
  $('status').textContent = (warning ? 'Warning' : 'Info') + ' · ' + text;
}
function reset() {
  hover = '';
  entities = starter ? [] : clone(initial);
  saved = Object.fromEntries(entities.map(e => [e.id, clone(e)]));
  tabs = entities.map(e => e.id);
  selected = tabs[0];
  cameras = {}; sections = {}; undo = []; redo = []; serial = 1;
  tabStart = frame = 0;
  grid = true; playing = edit = false;
  $('search').value = '';
  $('desk').style.removeProperty('--height');
  $('inspector').scrollTop = 0;
  render();
  message(starter ? 'Create the first definition with + in Project entities' : 'Select a definition below to preview its graphic and hitbox');
}
function select(id, resetFrame = id !== selected) {
  if (id && !tabs.includes(id)) tabs.push(id);
  if (resetFrame) { frame = 0; $('inspector').scrollTop = 0; }
  if (!id) edit = false;
  selected = id;
  playing = false;
  render();
  const e = active();
  message(e ? e.name+' · '+(locations[id] ? 'Used on 3 maps' : 'No placements') : 'No entity selected');
}
function snapshot() {
  return {selected, entities:clone(entities)};
}
function change(patch) {
  const before = snapshot();
  patch();
  if (JSON.stringify(entities) === JSON.stringify(before.entities)) return;
  undo.push(before); redo = [];
  select(selected, selected !== before.selected);
}
function restore(from, to) {
  if (!from.length) return;
  to.push(snapshot());
  ({entities, selected} = from.pop());
  tabs = tabs.filter(id => entities.some(e => e.id === id));
  select(selected, true);
}
function add(copy) {
  const prototype = copy ? {...active(), name:active().name+' copy'} :
    {name:'New pickup', kind:'Pickup', graphic:'', x:0, y:0, width:8, height:8, effect:'Coin', value:1};
  $('search').value = '';
  change(() => {
    selected = 'entity-'+serial++;
    entities.push({...prototype, id:selected});
  });
}
function save(all) {
  if (all) saved = Object.fromEntries(entities.map(e => [e.id, clone(e)]));
  else if (active()) saved[selected] = clone(active());
  render();
  message('Preview only · '+(all ? 'Project saved' : 'Saved '+active().name+' only'));
}
function rename() {
  $('search').value = '';
  cards();
  const e = active();
  const label = document.querySelector('.card[aria-pressed=true] span');
  const input = document.createElement('input');
  input.value = e.name;
  input.setAttribute('aria-label', 'Rename entity');
  label.replaceWith(input);
  input.onclick = ev => ev.stopPropagation();
  input.onblur = () => { if (input.isConnected) cards(); };
  input.onkeydown = ev => {
    ev.stopPropagation();
    if (ev.key === 'Escape') input.blur();
    if (ev.key !== 'Enter') return;
    const value = input.value.trim();
    if (!value) return message('Enter a name for this definition', true);
    input.onblur = null;
    change(() => { e.name = value; });
    cards();
  };
  input.focus(); input.select();
}

// The preview draws the same indexed rows in the inspector, cards and canvas.
function pixels(ctx, name, x, y, z) {
  poses[name]?.forEach((row, j) => [...row].forEach((ink, i) => {
    if (ink === '.') return;
    ctx.fillStyle = suit[parseInt(ink,16)];
    ctx.fillRect(x+i*z, y+j*z, z, z);
  }));
}
function thumb(name, size = 26) {
  return `<canvas width="${size}" height="${size}" data-pose="${loops[name]?.[0] || name}"></canvas>`;
}
function drawThumbs(region) {
  region.querySelectorAll('canvas[data-pose]').forEach(canvas => {
    const name = canvas.dataset.pose;
    if (!name) return;
    const n = poses[name].length;
    const z = Math.min(4, Math.floor(canvas.width/n));
    const d = Math.floor((canvas.width-n*z)/2);
    pixels(canvas.getContext('2d'), name, d, d, z);
  });
}
function toolbar() {
  const e = active(), freeze = edit || !loops[e?.graphic];
  $('tools').innerHTML = tool('undo','Undo (Ctrl+Z)',!undo.length) + tool('redo','Redo (Ctrl+Shift+Z)',!redo.length) +
    tool('grid','Grid',!e,grid) + tool('center','Center on origin',!e) + '<i></i>' +
    tool('back','Previous frame',freeze) + (playing ? tool('pause','Pause') : tool('play','Play animation',freeze)) +
    tool('forward','Next frame',freeze);
  $('modes').innerHTML = ['Preview','Hitbox'].map((label,i) =>
    `<button data-action="${label.toLowerCase()}" aria-pressed="${!!i === edit}" ${!e ? 'disabled' : ''}>
      ${icon(label.toLowerCase())}${label}</button>`).join('');
  $('actions').innerHTML = tool('save','Save entity',!e || !dirty(e)) + tool('create','New entity') +
    tool('copy','Duplicate entity',!e) + tool('rename','Rename entity',!e) +
    tool('remove',locations[selected] ? 'In use · remove or reassign placements first' : 'Delete definition',!e || !!locations[selected]);
  $('saveAll').disabled = !entities.some(dirty) && Object.keys(saved).length === entities.length;
  $('saveAll').classList.toggle('active', !$('saveAll').disabled);
}
function openTabs(reveal = true) {
  const overflow = tabs.length > (compact() ? 3 : 4);
  const count = overflow ? (compact() ? 2 : 4) : tabs.length;
  const index = tabs.indexOf(selected);
  tabStart = Math.max(0, Math.min(tabStart,tabs.length-count));
  if (reveal && (index < tabStart || index >= tabStart+count)) tabStart = Math.max(0,index-count+1);
  const visible = tabs.slice(tabStart,tabStart+count);
  const arrows = overflow ? tool('prev','Earlier tabs',!tabStart) + tool('next','Later tabs',tabStart+count >= tabs.length) : '';
  $('tabs').innerHTML = tabs.length < 2 ? '' : visible.map(id => {
    const e = entities.find(item => item.id === id);
    const name = escapeText(e.name);
    return `<div class="tab ${id === selected ? 'active' : ''} ${dirty(e) ? 'dirty' : ''}">
      <button data-select="${id}" title="${name}">${name}</button>
      <button class="close" data-close="${id}" title="Close view" aria-label="Close ${name}">×</button></div>`;
  }).join('')+arrows;
}
function cards() {
  const filter = $('search').value.trim().toLowerCase();
  const shown = entities.filter(e => e.name.toLowerCase().includes(filter));
  const unsaved = entities.filter(dirty).length;
  $('count').textContent = (filter ? shown.length+' of ' : '')+entities.length + (unsaved ? ' · '+unsaved+' unsaved' : ' total');
  $('cards').innerHTML = shown.map(e => `<button class="card" title="${escapeText(e.name)} · ${e.id}"
    data-select="${e.id}" aria-pressed="${e.id === selected}">${thumb(e.graphic,46)}
    <span class="truncate">${dirty(e) ? '● ' : ''}${escapeText(e.name)}<br>${e.kind} · ${e.graphic || 'No graphic'}</span>
    </button>`).join('') || (entities.length ? 'No matches' : 'No entities');
  drawThumbs($('cards'));
  const card = document.querySelector('.card[aria-pressed=true]');
  if (card) {
    const view = $('cards');
    const top = card.offsetTop-view.offsetTop;
    if (top < view.scrollTop || top+53 > view.scrollTop+view.clientHeight) view.scrollTop = top;
  }
}

function graphicLabel(name) {
  return name ? (loops[name] ? 'Animation' : 'Sprite') + ' · ' + name : 'No graphic';
}
function inspector() {
  const e = active();
  const panel = $('inspector');
  if (!e) {
    panel.innerHTML = '<details open><summary>Definition</summary><div class="fields">No entity selected</div></details>';
    return;
  }
  const refs = locations[e.id];
  const lock = 'Remove or reassign placements in Map before changing the kind';
  function section(title, suffix, content) {
    const expanded = sections[title] ?? (title !== 'Used in maps' || !compact());
    return `<details ${expanded ? 'open' : ''}><summary data-section="${title}">${title}<small>${suffix}</small></summary>${content}</details>`;
  }
  function choices(key, values, locked) {
    return values.map(v => `<button data-${key}="${v}" aria-pressed="${e[key] === v}"
      ${locked ? 'disabled title="'+lock+'"' : ''}>${v}</button>`).join('');
  }
  const def = section('Definition', 'ID · '+e.id, `<div class="fields">
    <div class="line"><span>Kind ${refs ? icon('lock') : ''}</span>${choices('kind',['Player','Pickup'],refs)}</div>
    <div class="line"><span>Graphic</span><button id="graphic" data-action="graphic" aria-haspopup="listbox">
      ${thumb(e.graphic)}<span class="truncate">${graphicLabel(e.graphic)}</span>${icon('down')}</button></div>
    </div>`);
  const hitbox = section('Hitbox', 'Pixels', `<div class="fields dimensions">${['x','y','width','height'].map((key,i) =>
    `<label>${['X','Y','Width','Height'][i]}<input data-field="${key}" value="${e[key]}" title="${i < 2 ? '−128 to 127' : '1 to 255'} · Enter to apply"></label>`).join('')}</div>`);
  const pickup = e.kind === 'Pickup' ? section('Pickup', '', `<div class="fields reward">
    <div class="line"><span>Effect</span>${choices('effect',['Score','Coin'])}</div>
    <div class="line"><span>Value</span><input aria-label="Value" data-field="value" title="0 to 65535 · Enter to apply" value="${e.value}"></div></div>`) : '';
  const maps = refs ? refs.map((cell,i) => `<div><span>${['Cinder','Shoal','Shard'][i]}</span><span>${i ? 'room'+(i+1) : 'main'}</span><span>(${cell})</span></div>`).join('') : 'No placements';
  panel.innerHTML = def + hitbox + pickup + section('Used in maps', refs ? '3 placements' : '0 placements', '<div class="usage">'+maps+'</div>');
  drawThumbs(panel);
  for (const field of panel.querySelectorAll('input')) {
    const key = field.dataset.field;
    const [min,max] = key === 'value' ? [0,65535] : key.length === 1 ? [-128,127] : [1,255];
    field.onfocus = () => { field.select(); message('Enter to apply · Esc to cancel · '+min+' to '+max); };
    field.onblur = () => { field.value = e[key]; };
    field.onkeydown = ev => {
      if (ev.key === 'Escape') field.blur();
      if (ev.key !== 'Enter') return;
      const value = Number(field.value);
      if (!/^-?\d+$/.test(field.value) || value < min || value > max) {
        message('Use a whole number from '+min+' to '+max, true);
        field.select();
        return;
      }
      field.blur();
      change(() => { e[key] = value; });
    };
  }
}
let options, cursor;
function listGraphics() {
  const text = $('query').value.toLowerCase();
  options = ['', ...Object.keys(poses), ...Object.keys(loops)].filter(name => graphicLabel(name).toLowerCase().includes(text));
  cursor = Math.max(0,options.indexOf(active().graphic));
  $('options').innerHTML = options.map((name,i) =>
    `<button data-option="${i}">${thumb(name)}${graphicLabel(name)}${name === active().graphic ? ' ✓' : ''}</button>`).join('') || 'No matches';
  drawThumbs($('options'));
  highlight();
}
function highlight() {
  const rows = $('options').children;
  Array.from(rows).forEach((row,i) => row.classList.toggle('hover',i === cursor));
  const row = rows[cursor];
  if (row) $('options').scrollTop = row.offsetTop - $('options').offsetTop - 68;
}
function chooseGraphic(i) {
  $('picker').hidden = true;
  if (options[i] === undefined || active().graphic === options[i]) return;
  change(() => { active().graphic = options[i]; frame = 0; });
}
$('query').oninput = listGraphics;
$('query').onkeydown = ev => {
  if (ev.key === 'Escape') { ev.preventDefault(); $('picker').hidden = true; $('graphic').focus(); }
  if (ev.key === 'Enter') chooseGraphic(cursor);
  if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
    ev.preventDefault();
    cursor = Math.max(0,Math.min(options.length-1,cursor+(ev.key === 'ArrowDown' ? 1 : -1)));
    highlight();
  }
};
function readout() {
  const e = active();
  const b = drag?.box || e;
  $('readout').textContent = !e ? '' : `Hitbox (${b.x}, ${b.y})  ·  ${b.width} × ${b.height} px` +
    (hover ? '    ·    Pixel '+hover : edit && !compact() ? '    ·    Drag to move or resize' : '');
}
function paint() {
  if (comparing) return;
  const e = active(), canvas = $('picture');
  const w = canvas.width = canvas.clientWidth, h = canvas.height = canvas.clientHeight;
  const ctx = canvas.getContext('2d');
  $('box').hidden = !e;
  $('empty').hidden = !!e;
  if (e && $('empty').firstChild) $('empty').replaceChildren();
  readout();
  if (!e) {
    $('heading').textContent = 'Entities';
    $('empty').innerHTML = '<b>Create your first entity</b>Start with a player or a pickup.'+tool('create','New entity');
    return;
  }
  const cam = camera(), z = cam.zoom;
  const seq = loops[e.graphic];
  const name = seq ? seq[frame] : e.graphic;
  const large = poses[name]?.length === 16;
  const x = Math.round(w/2-4*z)+cam.x;
  const y = Math.round(h/2 - (large ? 0 : 4*z)) + cam.y;
  origin = {x,y};
  const detail = seq ? (frame+1)+' / 2 · '+seq[2]+' t' : '';
  $('heading').innerHTML = `<span>${escapeText(e.name)} · ${e.graphic || 'No graphic'} · ${z}×</span><span>${detail}</span>`;
  if (grid) {
    ctx.fillStyle = '#202c3b';
    for (let i=x%(8*z); i<w; i+=8*z) ctx.fillRect(i,0,1,h);
    for (let i=y%(8*z); i<h; i+=8*z) ctx.fillRect(0,i,w,1);
    ctx.fillStyle = '#30607e';
    ctx.fillRect(x,0,1,h); ctx.fillRect(0,y,w,1);
  }
  pixels(ctx, name, x-(large ? 4*z : 0), y-(large ? 8*z : 0), z);
  ctx.fillStyle='#f4f8ff';
  ctx.fillRect(x-6,y-1,13,2); ctx.fillRect(x-1,y-6,2,13);
  const b = drag?.box || e;
  Object.assign($('box').style, {left:x+b.x*z+'px', top:y+b.y*z+'px', width:b.width*z+'px', height:b.height*z+'px'});
  $('box').classList.toggle('edit',edit);
  if (drag?.box) document.querySelectorAll('.dimensions input').forEach(el => { el.value = b[el.dataset.field]; });
}
function tick(now) {
  const seq = loops[active()?.graphic];
  if (!comparing && playing && seq && now-lastTick >= seq[2]*1000/60) {
    frame = 1-frame;
    lastTick = now;
    paint();
  }
  requestAnimationFrame(tick);
}
function resize() {
  const w = $('desk').offsetWidth;
  scale = Math.min(1,document.body.clientWidth > 28 ? (document.body.clientWidth-28)/w : 1);
  $('stage').style.width = w*scale+'px';
  $('stage').style.height = $('desk').offsetHeight*scale+'px';
  $('desk').style.transform = 'scale('+scale+')';
}
function render() {
  $('before').hidden = !comparing;
  $('mock').hidden = comparing;
  $('sample').hidden = comparing;
  $('before').src = 'images/before-'+(compact() ? '848' : '1160')+'.png';
  for (const [id,on] of Object.entries({current:comparing,proposal:!comparing,narrow:compact(),wide:!compact()})) {
    $(id).setAttribute('aria-pressed',on);
  }
  $('tour').textContent = comparing ? 'Current editor · Cinder project. Choose Proposal to try the new controls.' :
    starter ? 'Lesson 4 · Click +, rename the pickup Astronaut, choose Player and assign Walk.' :
      'Try Hitbox, drag the gold box, then Undo. Open Food to compare pickup settings.';
  $('sample').textContent = starter ? 'Show three planets' : 'Start from Lesson 4';
  resize();
  $('picker').hidden = true;
  if (comparing) return;
  toolbar(); openTabs(); cards(); inspector(); paint();
}

function cancelDrag() {
  if (!drag) return;
  if (drag.cam) Object.assign(camera(),drag.cam);
  if (drag.height) $('desk').style.setProperty('--height',drag.height+'px');
  drag = null;
  if (active()) document.querySelectorAll('.dimensions input').forEach(el => { el.value = active()[el.dataset.field]; });
  paint();
}
$('board').onpointerdown = ev => {
  if (!active() || drag) return;
  if (!$('picker').hidden) return;
  const start = {x:ev.clientX, y:ev.clientY};
  if (ev.button === 1 || (ev.button === 0 && space)) drag = {...start,cam:{...camera()}};
  else if (edit && ev.button === 0 && $('box').contains(ev.target)) {
    drag = {...start,box:{...active()},resize:ev.target.tagName === 'I'};
  }
  if (drag) {
    hover = '';
    ev.preventDefault();
    $('board').setPointerCapture(ev.pointerId);
  }
};
$('grip').onpointerdown = ev => {
  if (ev.button !== 0 || drag || !$('picker').hidden) return;
  drag = {x:ev.clientX,y:ev.clientY,height:$('browser').offsetHeight};
  $('grip').setPointerCapture(ev.pointerId);
};
function clamp(v,lo,hi) { return Math.min(hi, Math.max(lo,v)); }
window.addEventListener('pointermove',ev => {
  if (!drag) return;
  const dx = (ev.clientX-drag.x)/scale, dy = (ev.clientY-drag.y)/scale;
  if (drag.height) {
    $('desk').style.setProperty('--height',clamp(Math.round(drag.height-dy),108,compact()?166:282)+'px');
  } else if (drag.cam) {
    camera().x = drag.cam.x+Math.round(dx);
    camera().y = drag.cam.y+Math.round(dy);
  } else {
    const x = Math.round(dx/camera().zoom), y = Math.round(dy/camera().zoom);
    const e = active();
    if (drag.resize) {
      drag.box.width = clamp(e.width+x,1,255);
      drag.box.height = clamp(e.height+y,1,255);
    } else {
      drag.box.x = clamp(e.x+x,-128,127);
      drag.box.y = clamp(e.y+y,-128,127);
    }
  }
  paint();
});
window.addEventListener('pointerup',() => {
  const b = drag?.box;
  drag = null;
  if (b) change(() => Object.assign(active(),b));
});
$('board').onpointermove = ev => {
  if (!active() || drag) return;
  const r = $('picture').getBoundingClientRect();
  hover = [Math.floor(((ev.clientX-r.left)/scale-origin.x)/camera().zoom),
    Math.floor(((ev.clientY-r.top)/scale-origin.y)/camera().zoom)].join(', ');
  readout();
};
$('board').onpointerleave = () => { hover = ''; readout(); };
$('board').onwheel = ev => {
  if (!active() || drag || !$('picker').hidden) return;
  ev.preventDefault();
  const cam = camera();
  if (ev.ctrlKey || ev.metaKey) cam.zoom = clamp(cam.zoom-Math.sign(ev.deltaY),1,8);
  else cam[ev.shiftKey?'x':'y'] -= Math.sign(ev.deltaY)*24;
  paint();
};
const actions = {
  save:() => save(false), create:() => add(false), copy:() => add(true), rename,
  remove:() => {
    if (!active() || locations[selected]) return;
    change(() => {
      entities = entities.filter(e => e.id !== selected);
      tabs = tabs.filter(id => id !== selected);
      selected = tabs.at(-1) || entities[0]?.id;
      if (selected && !tabs.includes(selected)) tabs.push(selected);
      });
    message('Definition removed · Save project to keep the deletion');
  },
  undo:() => restore(undo,redo), redo:() => restore(redo,undo),
  prev:() => { tabStart--; openTabs(false); }, next:() => { tabStart++; openTabs(false); },
  graphic:() => {
    $('picker').hidden = false;
    $('query').value = '';
    $('query').focus();
    listGraphics();
  },
  grid:() => { grid = !grid; toolbar(); paint(); },
  center:() => { Object.assign(camera(),{x:0,y:0}); paint(); },
  preview:() => { edit = false; toolbar(); paint(); message('Preview · Hover to inspect a pixel. Dragging cannot move the hitbox.'); },
  hitbox:() => {
    edit = true; playing = false;
    sections.Hitbox = true;
    render();
    message('Drag inside the box to move it or drag its corner to resize · Esc cancels');
  },
  play:() => { lastTick = performance.now(); playing = true; toolbar(); },
  pause:() => { playing = false; toolbar(); },
  forward:() => { frame = 1-frame; playing = false; toolbar(); paint(); },
  back:() => actions.forward() // All three sample loops have two frames.
};
$('mock').addEventListener('click',ev => {
  if (!$('picker').hidden && !$('picker').contains(ev.target)) {
    $('picker').hidden = true;
    return;
  }
  const summary = ev.target.closest('summary');
  if (summary) {
    const section = summary.parentElement;
    sections[summary.dataset.section] = !section.open;
    requestAnimationFrame(() => {
      if (!section.open) return;
      const panel = $('inspector');
      const overflow = section.getBoundingClientRect().bottom - panel.getBoundingClientRect().bottom;
      if (overflow > 0) panel.scrollTop += Math.ceil(overflow/scale);
    });
  }
  const b = ev.target.closest('button');
  if (!b || b.disabled || drag) return;
  const {action,select:id,close,kind,effect,option} = b.dataset;
  if (b.id === 'saveAll') save(true);
  if (action) actions[action]();
  if (id) select(id);
  if (close) {
    const i = tabs.indexOf(close);
    tabs.splice(i,1);
    select(close === selected ? tabs[Math.min(tabs.length-1,i)] : selected);
  }
  if (kind && !locations[selected] && kind !== active().kind) change(() => {
    const e = active();
    e.kind = kind;
    if (kind === 'Pickup') { e.effect = 'Coin'; e.value = 1; }
    else { delete e.effect; delete e.value; }
  });
  if (effect) change(() => { active().effect = effect; });
  if (option !== undefined) chooseGraphic(+option);
});
$('search').oninput = cards;
$('search').onkeydown = ev => {
  if (ev.key === 'Escape') { ev.preventDefault(); $('search').value = ''; cards(); }
  if (['Escape','Enter'].includes(ev.key)) $('search').blur();
};
let space = false;
window.addEventListener('keydown',ev => {
  if (comparing) return;
  if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === 's') ev.preventDefault();
  if (ev.target instanceof HTMLInputElement) return;
  if (ev.key === 'Escape') { cancelDrag(); $('picker').hidden = true; }
  if (drag || !$('picker').hidden) return;
  if (ev.code === 'Space' && (ev.target === document.body || !ev.target.matches(':focus-visible'))) {
    space = true;
    ev.preventDefault();
  }
  if (ev.ctrlKey || ev.metaKey) {
    const key = ev.key.toLowerCase();
    if (key === 'z' || key === 's') {
      ev.preventDefault();
      if (ev.repeat) return;
      if (key === 's') save(true);
      else if (ev.shiftKey) actions.redo();
      else actions.undo();
    }
  }
});
window.addEventListener('keyup',ev => { if (ev.code === 'Space') space = false; });
window.addEventListener('pointercancel',cancelDrag);
window.addEventListener('blur',() => {
  space = false;
  cancelDrag();
  if (playing) actions.pause();
  $('picker').hidden = true;
  if (document.activeElement instanceof HTMLInputElement) document.activeElement.blur();
});
window.addEventListener('resize',resize);
$('reset').onclick = () => { comparing = false; reset(); };
$('sample').onclick = () => { starter = !starter; reset(); };
$('current').onclick = () => { comparing = true; render(); };
$('proposal').onclick = () => { comparing = false; render(); };
for (const id of ['wide','narrow']) $(id).onclick = () => {
  $('desk').classList.toggle('compact',id === 'narrow');
  $('desk').style.removeProperty('--height');
  render();
};
$('desk').classList.toggle('compact',window.innerWidth < 1060);
reset();
requestAnimationFrame(tick);
