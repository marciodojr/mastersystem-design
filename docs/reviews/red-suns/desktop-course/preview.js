// Local design review. The only editable source is a string in this page.
const $ = selector => document.querySelector(selector)
const screenView = $('#screen')
const modal = $('dialog')
const images = '../../../guides/red-suns/images/'
const journey = '00-getting-started/journey.gif'
const platforms = [
  ['Windows · x64', 'windows-amd64.zip', 'Extract all files and open SMS Engine.exe.'],
  ['macOS · Apple silicon', 'macos-arm64.zip', 'Unzip the archive, move SMS Engine to Applications and open it.'],
  ['macOS · Intel', 'macos-amd64.zip', 'Unzip the archive, move SMS Engine to Applications and open it.'],
  ['Linux · x64', 'linux-amd64.tar.gz', 'Extract the archive. In the file manager, open the smsengine executable.']
]
const lessons = [
  ['Palettes', 'Give the suns their red', '01-palettes/assign.gif',
    'Assign Dusk to slot 0 and Suit to slot 1. Publish both, then try an independent copy in imports.', 'Check the swatches'],
  ['Tiles', 'Draw the rocket and crew', '02-tiles/pose.gif',
    'Draw World and Crew. Give the poses hardware slots before stamping the maps. Finish Terrain and publish all three sheets.', 'Review sprite patterns'],
  ['Maps', 'Make a bridge safe to cross', '03-maps/test-bridge.gif',
    'Use Env. to clear one blocked plank on Shoal. Try all three saved maps with a white square before adding actors.', 'Test maps'],
  ['Sprites & animations', 'Keep the boots planted', '04-sprites-and-animations/walk.gif',
    'Assemble eight poses and three loops. Preview Walk left, check the boot origin and watch the visor when you stop.', 'See the turn'],
  ['Entities', 'Bring both supplies home', '05-entities/move.gif',
    'Place three actors on each planet. Move Food two cells right on Cinder. Test the new pickup, then restore it for Lesson 6.', 'Test entities'],
  ['Sounds', 'Hear the last light', '06-sounds/roll.gif',
    'Make and publish five effects. Try the two warning pulses and the launch sound in a fresh copy with all three maps.', 'Test sounds'],
  ['Code', 'Fly the full route', 'from-editor-to-go/ration-and-clock.gif',
    'Use your saved Lesson 6 assets in a new copy called my-game. The starter route goes straight home after Cinder. Decide where the ship flies next.', 'Create game copy']
]
const route = ['departure()', 'visit(cinder)', 'visit(shoal)', 'visit(shard)', 'returnHome()']
const initial = [route[0], route[1], route[4]].join('\n')
let platform = 0, lesson, directory, source, saved, folderMode, folder, allocated, recovered
function reset() {
  lesson = 0
  directory = 'Documents/Red Suns'
  recovered = ''
  source = saved = initial
  allocated = false
}
function size() {
  const width = Number($('#size').value)
  const height = width === 848 ? 620 : 820
  const scale = Math.min(1, $('main').clientWidth / width)
  $('#viewport').style.cssText = `width:${width * scale}px;height:${height * scale}px`
  screenView.style.cssText = `width:${width}px;height:${height}px;transform:scale(${scale})`
}
function action(id, label, kind = '') {
  return `<button data-go="${id}" class="${kind}">${label}</button>`
}
function map(name) {
  return `<img src="${images}03-maps/${name.toLowerCase()}.png" alt="${name} map">`
}
function clip(file, label) {
  return `<img class="animated" src="${images}${file}" alt="${label}"><img class="still" src="${images}03-maps/cinder.png" alt="Cinder. Animated recordings hidden.">`
}
function frame(title, content, status, right = '') {
  return `<div class="window">
    <div class="bar"><strong>SMS Engine</strong><span class="muted">/</span>${title}<div class="push actions">${right}</div></div>
    <div class="inside">${content}</div><div class="bottom">${status}</div></div>`
}
function dialog(title, content, buttons) {
  modal.innerHTML = `<div class="stack"><h2 id="dialog-title">${title}</h2>${content}
    <div class="actions">${action('close','Cancel')}${buttons}</div></div>`
  if (!modal.open) modal.showModal()
}
function show(id, content, note) {
  if (modal.open) modal.close()
  screenView.innerHTML = content
  screenView.scrollTop = 0
  screenView.focus({preventScroll:true})
  $('#note').textContent = note
  for (const item of document.querySelectorAll('nav button')) {
    const section = ['finished','blank','existing'].includes(id) ? 'start' : id
    if (item.dataset.go === section) item.setAttribute('aria-current', 'step')
    else item.removeAttribute('aria-current')
  }
}
function guide() {
  show('guide', `<div class="guide">
    <figure>${clip(journey, 'The flight through the wormhole and three landings with labeled controls')}
      <figcaption>The yellow buttons show the keys. The clip skips ahead from the bridge on Shoal to the ice on Shard.</figcaption>
    </figure>
    <section class="stack"><div class="eyebrow">Learn SMS Engine · Play first</div>
      <h1>Escape the<span>Red Suns</span></h1>
      <p>Two suns are about to explode. You have thirty seconds on each planet to collect food and oxygen, dodge the patrol and get back to your rocket.</p>
      <p>Fly home once. Then draw the ship, build the worlds and write the route yourself.</p>
      <div class="download stack">
        <label for="platform"><strong>Choose your computer</strong></label>
        <select id="platform">${platforms.map(([name],i) => `<option value="${i}">${name}</option>`).join('')}</select>
        <div id="package"></div><small id="instructions"></small>
        ${action('start','Preview first launch →')}
        <small>Proposed packages · No download in this preview</small>
      </div>
    </section>
  </div>`, 'The opening uses the existing playthrough. Choose a platform to compare installation steps.')
  $('#platform').value = platform
  $('#platform').onchange = updatePlatform
  updatePlatform()
}
function updatePlatform() {
  platform = Number($('#platform').value)
  $('#package').textContent = 'smsengine-v1.24.0-' + platforms[platform][1]
  $('#instructions').textContent = platforms[platform][2]
}
function start() {
  show('start', frame('Start', `<div class="start stack">
    <div class="stack"><div class="eyebrow">SMS Engine · v1.24.0</div><h1>Choose a project</h1></div>
    <div class="choices">
      ${action('new', '<strong>New project</strong><span>Choose where to save a new game with the bundled library.</span>', 'choice')}
      ${action('open', '<strong>Open folder</strong><span>Continue a saved project or return to a course.</span>', 'choice')}
    </div>
    <div class="feature">
      <img class="cover" src="${images}03-maps/cinder.png" alt="Cinder and the two red suns">
      <div class="stack"><div class="eyebrow">Guided project</div><h2>Escape the Red Suns</h2>
        <p>Play the finished game, then make your own. Get a practice project, six checkpoints and a private library for your work.</p>
        ${action('setup', 'Set up Red Suns', 'primary')}</div>
    </div>
  </div>`, 'Included library · 8 palettes · 14 tile sets · 78 sounds'),
  'Try Set up Red Suns. New project and Open folder also work in this preview.')
}
const places = ['Documents', 'Games', 'Shared (read-only)', 'Existing project']
function pick(mode, index = 0) {
  folderMode = mode
  folder = index
  const setup = mode === 'setup', existing = mode === 'open'
  const placesHere = existing ? ['Red Suns / practice', 'Red Suns / cinder', 'Existing project', 'Empty folder'] : places
  const blocked = existing ? index === 3 : index > 1
  const destination = placesHere[index] + (setup ? '/Red Suns' : '/New game')
  const issue = existing ? 'This folder has no project. Choose another folder or start a new project.'
    : index === 2 ? 'Choose a folder you can write to. No files were created.'
    : 'A project already exists here. Open it or choose a different location.'
  const title = existing ? 'Open a project folder' : 'Choose a location'
  dialog(title, `<small>Sample folders for this review</small>
    <div class="options">${placesHere.map((label, i) => action('pick'+i, label, index === i ? 'active' : '')).join('')}</div>
    ${blocked ? `<p class="alert">${issue}</p>` : existing ? '<p>Open the saved project in this folder.</p>' :
     `<p>Create <strong>${destination}</strong> in a new folder. ${setup ? 'The finished game opens first.' : ''}</p>`}`,
    blocked ? '' : action('confirm', existing ? 'Open folder' : setup ? 'Create course' : 'Create project', 'primary'))
  modal.querySelector('.active').focus()
}
function confirmFolder() {
  if (folderMode === 'open') {
    if (folder === 0) return course()
    if (folder === 1) return finished()
  }
  if (folderMode === 'setup') {
    reset()
    directory = places[folder] + '/Red Suns'
    return finished()
  }
  const blank = folderMode === 'new'
  show(blank ? 'blank' : 'existing', frame(blank ? 'New game' : 'Existing project',
    `<div class="stack"><h2>${blank ? 'Your project is ready' : 'Project opened'}</h2>
      <p>Continue in the regular Tiles workspace. Find the included assets in Palettes, Tiles and Sound.</p>
      <div>${action('start','Return to startup')}</div></div>`, blank ? places[folder]+'/New game' : 'Existing project'),
    'This branch uses the ordinary workspace. The Red Suns course actions stay out of other projects.')
}
function finished(playing = false) {
  const display = playing ? `<div class="inside playback">${clip(journey,'Labeled journey from Earth to the three planets')}</div>` :
   `<div class="inside playback"><h2>Escape the Red Suns</h2>
     <p>Choose <strong>Build &amp; Play</strong> to begin at Earth.</p>
     <p>Tap <kbd>Z</kbd> to launch. Use <kbd>←</kbd> <kbd>↑</kbd> <kbd>↓</kbd> <kbd>→</kbd> to walk.<br>Bring both supplies back to the cyan hatch before the last light goes out.</p></div>`
  show('finished', `<div class="window">
    <div class="bar"><strong>SMS Engine</strong><span class="current">Emulator</span>
      <div class="push actions">${action('play','▷ Build &amp; Play',playing?'':'primary')}${action('switch','Open folder',playing?'primary':'')}</div></div>
    ${display}<div class="bottom">${directory}/cinder <span class="push">Finished game · Reference copy</span></div></div>`,
    'The recording stands in for the emulator. Open folder switches to practice. Toolbar labels are expanded for review.')
}
function switcher() {
  dialog('Escape the Red Suns', `<p>${directory}</p>
    <div class="options">${action('course','Practice · Continue the lessons')}
      ${action('imports','Imports · Test your publications')}
      ${action('finished','Cinder · Play the complete game')}
      ${action('recover','Recover a checkpoint…')}
      ${action('open','Browse folders…')}</div>`, '')
}
function recover() {
  dialog('Start from a checkpoint', `<p>Open the result of a lesson in a new practice copy. Your previous work stays in place.</p>
    <div class="options">${lessons.slice(0,6).map(([name],i) => action('restore'+i, `${i+1} · ${name}`)).join('')}</div>`, '')
}

function course(index = lesson) {
  lesson = index
  const [, title, file, text, label] = lessons[index]
  show('course', frame('Red Suns · Practice', `<div class="course">
    <aside class="rail"><div class="eyebrow">Guide · Jump to</div>
      ${lessons.map(([name],i) => action('lesson'+i, `${i+1}  ·  ${name}`, i === lesson ? 'active' : '')).join('')}
      <div class="utility options">${action('recover','Recover a copy…')}</div>
    </aside>
    <section class="detail">
      <div><h2>${title}</h2><p>${text}</p></div>
      <figure>${clip(file, title+ ' with labeled inputs')}</figure>
      <div class="actions">${action('test',label,'primary')}
        ${index < 6 ? action('lesson'+(index+1), 'Lesson '+(index+2)+' →','push') : ''}
      </div>
    </section>
  </div>`, `${directory}/practice${recovered}<span class="push success">Saved · Private library</span>`,
    action('switch', 'Open folder')), 'Review controls jump between steps. The clips show the current editors. In the app the guide stays in Markdown.')
}
function test() {
  if (lesson === 1) {
    dialog('Prepare for Sprites', `<p>Tile set <strong>Crew</strong> · 5 × 4 cells</p>
      <p>${allocated ? 'All 20 patterns already have slots. No changes needed.' :
      'Keep Ink samples in slots 0–16. Assign the 20 Crew drawings to slots 17–36. All fit below 256.'}</p>`,
      allocated ? '' : action('apply','Apply allocation','primary'))
    return
  }
  if (lesson === 6) {
    dialog('Create game copy', `<p>Use the six saved lessons in <strong>${directory}/practice${recovered}</strong>.</p>
      <p>Open a separate <strong>my-game</strong> project with all three worlds and a one-stop route. Previously saved game copies stay intact.</p>`,
      action('create','Create and open','primary'))
    return
  }
  const jobs = [
    ['Swatches', '01-palettes/assign.gif', 'Compare Dusk and Suit in the palette slots. Build the sample strips and reopen the assignments.'],
    null,
    ['Map test', '03-maps/test-bridge.gif', 'A separate copy tests the terrain. Clear the blocked plank in practice before trying again.'],
    ['Walk left', '04-sprites-and-animations/turn.gif', 'The reference visor stays left when the astronaut walks down. Compare your two poses.'],
    ['Entity test', '05-entities/launch.gif', 'A silent test copy uses the saved maps, crew and pickup rules.'],
    ['Sound test', '06-sounds/escape.gif', 'A test copy adds your five effects to the escape. Listen for two warning pulses in the app.']
  ]
  const [title,file,description] = jobs[lesson]
  dialog(title, `<p>${description}</p><figure>${clip(file, title)}<figcaption>Current lesson recording · Silent</figcaption></figure>`,
    action('course', 'Back to practice', 'primary'))
}
function parseRoute(value) {
  return value.split('\n').map(line => line.trim()).filter(Boolean)
}
function destinations(calls) {
  return ['Cinder','Shoal','Shard'].map((name,i) =>
    `<div class="world ${calls.includes(route[i+1]) ? '' : 'missing'}">${map(name)}${name}</div>`).join(' → ')
}
function code() {
  show('code', frame('Lesson 7 · Code', `<div class="coding">
    <section class="stack"><div class="eyebrow">One change · Two more planets</div>
      <h1>What comes after Cinder?</h1>
      <p>Your three maps are ready. The loop in <code>main</code> visits only the first one. Open <code>my-game/cmd/game.go</code> in a plain-text editor.</p>
      <p>After <code>visit(cinder)</code>, add <code>visit(shoal)</code> and then <code>visit(shard)</code>. Leave <code>returnHome()</code> last.</p>
      <p>Save the file, return to SMS Engine and choose <strong>Emulator → Build &amp; Play</strong>.</p>
      <div class="route" id="route"></div>
    </section>
    <section class="stack">
      <div class="stack source">
        <label for="editor"><strong>game.go</strong> · Text editor preview</label>
        <small>Inside the final <code>for { … }</code> loop</small>
        <textarea spellcheck="false" rows="6" id="editor" aria-label="Route in game.go"></textarea>
        <div class="actions">${action('example','Show solution')}${action('save','Save file','primary push')}</div>
      </div>
      <div class="line"><strong>Emulator</strong>${action('build','▷ Build &amp; Play','primary push')}</div>
      <small id="result" role="status"></small>
    </section>
  </div>`, `${directory}/my-game<span class="push">Lesson 6 assets · Independent copy</span>`,action('course','Practice')),
    'Edit the route or use Show solution. This preview checks five lines of text. SMS Engine would compile the actual file.')
  $('#editor').value = source
  $('#editor').oninput = () => {
    source = $('#editor').value
    updateCode()
  }
  updateCode()
}
function updateCode() {
  $('#route').innerHTML = destinations(parseRoute(saved))
  $('#result').textContent = source !== saved ? 'Unsaved changes. The map strip follows the saved file.' : 'File saved. Build to check your route.'
}
function build() {
  const lines = parseRoute(saved)
  const hint = text => { $('#result').textContent = text }
  if (source !== saved) return hint('Save your edit first. The previous build is still available.')
  if (lines.join('\n') === initial) return hint('Earth → Cinder → HOME. Add both missing visits before returning home.')
  if (lines.join('\n') !== route.join('\n')) {
    const index = route.findIndex((line, i) => line !== lines[i])
    return hint(index === -1 ? 'Remove the extra line after returnHome().' :
      `Check line ${index+1}. This route expects ${route[index]}. Save and try again.`)
  }
  show('code', frame('Emulator · my-game', `<div class="stack" style="max-width:940px;align-items:center">
      <div class="eyebrow success">Route complete</div><h1>All three stops on the way home</h1>
      <div class="route">${destinations(lines)}</div>
      <p>Leave Earth, launch from each hatch with both supplies, then look for <strong>HOME</strong>. Press <kbd>Z</kbd> to fly again.</p>
      <div class="actions">${action('code','Edit again')}${action('play','Compare the opening flight','primary')}</div>
    </div>`, `${directory}/my-game · Route preview`),
    'The map strip represents the saved calls. The real completion check is an actual flight to HOME using the reader’s own assets.')
}
function navigate(id) {
  if (id.startsWith('pick')) return pick(folderMode, Number(id.slice(4)))
  if (id.startsWith('lesson')) return course(Number(id.slice(6)))
  if (id.startsWith('restore')) {
    const checkpoint = Number(id.slice(7))
    recovered = '-after-' + (checkpoint+1)
    allocated = checkpoint >= 1
    return course(checkpoint+1)
  }
  switch(id) {
    case 'guide': return guide()
    case 'start': return start()
    case 'course': return course()
    case 'code': return code()
    case 'new': case 'open': case 'setup': return pick(id)
    case 'confirm': return confirmFolder()
    case 'play': return finished(true)
    case 'finished': return finished()
    case 'switch': return switcher()
    case 'close': return modal.close()
    case 'recover': return recover()
    case 'imports':
      return dialog('Imports', `<p>Open a second project in the same private library. Change the imported Dusk ink and check that the original is still red.</p><figure>${clip('01-palettes/copy.gif','Copying a palette into imports')}</figure>`, action('course','Return to practice','primary'))
    case 'test': return test()
    case 'apply':
      allocated = true
      modal.close()
      $('#note').textContent = 'Crew now uses slots 17–36 in this simulation. Review again to check that no duplicate slots appear.'
      return
    case 'create':
      source = saved = initial
      return code()
    case 'example':
      source = $('#editor').value = route.join('\n')
      return updateCode()
    case 'save':
      saved = source
      return updateCode()
    case 'build': return build()
  }
}
document.addEventListener('click', event => {
  const button = event.target.closest('[data-go]')
  if (button) navigate(button.dataset.go)
})
function motion(hide) {
  document.body.classList.toggle('hide-gifs', hide)
  $('#motion').setAttribute('aria-pressed', String(hide))
  $('#motion').textContent = hide ? 'Show GIFs' : 'Hide GIFs'
}
$('#motion').onclick = () => motion(!document.body.classList.contains('hide-gifs'))
$('#reset').onclick = () => { platform = 0; reset(); guide() }
$('#size').onchange = size
window.addEventListener('resize', size)
const params = new URLSearchParams(location.search)
$('#size').value = params.get('width') === '848' ? '848' : '1160'
size()
reset()
motion(matchMedia('(prefers-reduced-motion: reduce)').matches)
const step = params.get('step') || ''
navigate(/^(start|course|code|finished|lesson[0-6])$/.test(step) ? step : 'guide')
