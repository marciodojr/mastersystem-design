// Review excerpts only. The published site would render the course Markdown.
const excerpts = [
  {
    title: 'Escape the Red Suns',
    intro: 'A wormhole drops you between two dying suns. Each landing gives you thirty seconds to collect food and oxygen, dodge a patrol and get back to the rocket. Fly home once, then build the game yourself.',
    file: '00-getting-started/journey.gif',
    caption: 'The yellow labels show each held button. The flight skips ahead from the bridge on Shoal to the ice on Shard.',
    steps: [
      'Open SMS Engine and choose <b>Set up Red Suns</b>. Choose a location and confirm <b>Create course</b>.',
      'In the finished <b>cinder</b> project, choose <b>Emulator → Build &amp; Play</b>. Tap <b>Z</b> at Earth. Walk with the arrow keys. Tap <b>Z</b> at the hatch with both supplies to launch.',
      'Choose <b>Open folder → Practice</b>. You’ll build your own game here, keeping the finished one for comparison.'
    ]
  },
  {
    title: 'Give the suns their red',
    intro: 'A palette gives each ink a color. The two suns share one ink, so you can change both with a single click.',
    file: '01-palettes/create.gif',
    caption: 'Create the Dusk palette and give ink A its bright red.',
    steps: [
      'In <b>Palettes → Editor</b>, choose <b>New palette → Blank</b>. Name it Dusk and press <b>Enter</b>.',
      'Select ink A in the small strip, then the fourth square in the first row of SMS master colors. Check for <b>SMS $03</b>.',
      'When Dusk and Suit are complete, assign them to slots 0 and 1. Save, publish both and try changing an imported copy in <b>Imports</b>.'
    ]
  },
  {
    title: 'Give the astronaut a left stride',
    intro: 'A tile holds eight rows of eight pixels. Several tiles can form one pose. Set aside the astronaut’s poses before the larger landscapes take up the available slots.',
    file: '02-tiles/pose.gif',
    caption: 'Pose only keeps the stride available in Sprites and hides it from the Map brush.',
    steps: [
      'In <b>Tiles → Editor</b>, open Crew and choose the Sprite preview. Pick a stride under <b>Groups</b> and turn on <b>Pose only</b>.',
      'Choose <b>Review sprite patterns</b>. Check that the 20 Crew drawings will occupy slots 17–36, then choose <b>Apply allocation</b>.',
      'Save and reopen Crew. Check both left-facing poses in Sprites before continuing to the terrain.'
    ]
  },
  {
    title: 'Make a bridge safe to cross',
    intro: 'The planks tell you where to walk. The environment layer decides whether your boots can actually cross.',
    file: '03-maps/test-bridge.gif',
    caption: 'Paint blocks a plank on Shoal. Erase opens the crossing without changing the artwork.',
    steps: [
      'In <b>Map → Shoal → Env.</b>, choose <b>Solid</b>. Paint cell (24, 13) and choose <b>Save map</b>.',
      'Choose <b>Emulator → Red Suns → Test maps</b>. Use <b>Build &amp; Play</b> in the copy. The white square stops on the east bridge.',
      'Return to Practice, erase the same flag and save. Make a fresh test copy and cross the bridge.'
    ]
  },
  {
    title: 'Set the pace of a patrol',
    intro: 'An animation holds each pose for a number of ticks. The astronaut walks briskly. The alien takes twice as long to change pose.',
    file: '04-sprites-and-animations/hold.gif',
    caption: 'Select both Patrol frames and change each hold from 8 ticks to 16.',
    steps: [
      'Open <b>Sprites → Animations</b> and select Patrol. Select the first block, then hold <b>Shift</b> and click the second.',
      'Set the duration to <b>16</b> and press <b>Enter</b>. Save and play the sequence.',
      'Check the full loop takes 32 ticks. Compare it with Walk and Walk left at 16 ticks each.'
    ]
  },
  {
    title: 'Move a ration and test the pickup',
    intro: 'An entity defines what a ration does. A placement tells the game where to find this particular pack.',
    file: '05-entities/move.gif',
    caption: 'Move Food two cells right on Cinder. Only this placement changes.',
    steps: [
      'In <b>Map → Cinder → Entities</b>, right-click Food at (8, 9). Press <b>M</b>, click (10, 9) and save.',
      'Choose <b>Emulator → Red Suns → Test entities</b> and build the copy. Walk to the old cell. The cargo slot should still be empty.',
      'Walk two more cells right and look for <b>GET AIR</b>. Return to Practice and put Food back at (8, 9). Save.'
    ]
  },
  {
    title: 'Hear the last light',
    intro: 'Two short beeps warn you when time is running out. A silent step between them makes the warning easy to recognize.',
    file: '06-sounds/roll.gif',
    caption: 'In Piano Roll the second pulse is higher. Press Space in the app to hear both pulses. The recording is silent.',
    steps: [
      'Open Warning in <b>Sound → Editor</b>. Between the two ten-frame pulses, set a six-frame step with Tone 1 attenuation 15.',
      'Choose <b>Piano Roll</b> and press <b>Space</b>. Look for a gap and listen for two separate beeps.',
      'Save all five sounds. Choose <b>Emulator → Red Suns → Test sounds</b> and build the copy. Wait for the last light on Cinder.'
    ]
  },
  {
    title: 'Write the route home in Go',
    intro: 'Your artwork defines three worlds. The last loop in the game chooses which ones to visit. Try changing the route with just two lines.',
    steps: [
      'In <b>Emulator → Red Suns</b>, choose <b>Create game copy</b>. Build and play <b>my-game</b>. After Cinder you arrive home early.',
      'Choose <b>Open Go source</b> to edit <b>game.go</b> in a text editor. Add <code>visit(shoal)</code> and <code>visit(shard)</code> after <code>visit(cinder)</code>. Save the file.',
      'Return to SMS Engine and choose <b>Emulator → Build &amp; Play</b>. Cross the islands, escape the ice and look for <b>HOME</b>.'
    ]
  }
]

const links = [...document.querySelectorAll('aside nav a')]
const pages = [...document.querySelectorAll('main > section')]
const reduced = matchMedia('(prefers-reduced-motion: reduce)')
function recording(lesson) {
  const figure = document.querySelector('#example')
  figure.replaceChildren()
  figure.hidden = !lesson.file
  if (!lesson.file) return
  const image = new Image()
  image.alt = lesson.caption
  const caption = document.createElement('figcaption')
  caption.textContent = lesson.caption
  const toggle = document.createElement('button')
  function display(visible) {
    if (visible) image.src = '../../../guides/red-suns/images/' + lesson.file
    image.hidden = !visible
    toggle.textContent = visible ? 'Hide recording' : 'Show recording'
    toggle.setAttribute('aria-expanded', String(visible))
  }
  toggle.onclick = () => display(image.hidden)
  display(!reduced.matches)
  figure.append(image, caption, toggle)
}

function render(event) {
  const index = links.findIndex(link => link.hash === location.hash)
  const active = index >= 0 ? 'tutorials' : location.hash === '#install' ? 'install' : 'home'
  for (const page of pages) page.hidden = page.dataset.page !== active
  for (const link of document.querySelectorAll('nav a')) {
    const current = link.closest('header') ? link.hash === '#' + active : link === links[index]
    if (current) link.setAttribute('aria-current','page')
    else link.removeAttribute('aria-current')
  }
  if (index >= 0) {
    const lesson = excerpts[index]
    document.querySelector('#step').textContent = index === 0 ? 'Play first' : 'Lesson ' + index + ' of 7 · ' + links[index].textContent.replace(/^\d+\s+/, '')
    document.querySelector('#title').textContent = lesson.title
    document.querySelector('#intro').textContent = lesson.intro
    recording(lesson)
    document.querySelector('#instructions').innerHTML =
      '<ol>' + lesson.steps.map((step, i) => '<li>' + step +
        (!lesson.file && i === 1 ? '<pre><code>for {\n    departure()\n    visit(cinder)\n    visit(shoal)\n    visit(shard)\n    returnHome()\n}</code></pre>' : '') + '</li>').join('') + '</ol>'
    const previous = links[index - 1], next = links[index + 1]
    document.querySelector('#paging').innerHTML =
      (previous ? '<a href="' + previous.hash + '">← Previous</a>' : '<a href="#install">Install SMS Engine</a>') +
      (next ? '<a class="button" href="' + next.hash + '">' + next.textContent + ' →</a>' :
      '<a class="button" href="preview.html?step=code">Try the code preview ↗</a>')
  }
  const heading = document.querySelector('main > section:not([hidden]) h1')
  document.title = heading.textContent + ' · SMS Engine website preview'
  if (event) {
    heading.tabIndex = -1
    heading.focus({preventScroll:true})
  }
  window.scrollTo(0,0)
}
window.addEventListener('hashchange', render)
render()
