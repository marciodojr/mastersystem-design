//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	columns     = 32
	rows        = 24
	solid       = 1
	hazard      = 4
	trailRow    = 16
	trailColumn = 12
	trailStart  = trailRow*columns + trailColumn
	litMarker   = 138
	spawn       = 1

	pagePattern = 82
	windPattern = 321
	firePattern = 178 // Fixed flame; slots 163 and 177 change with the ruins torches.
	pageRow     = 12
	pageColumn  = 8

	south = 0
	north = 1
	west  = 2
	east  = 3
)

// The first twelve library sprites are grouped by direction, each with
// a standing pose and two strides. Cache their tile references at boot.
var heads [12]uint8
var bodies [12]uint8

func loadTraveler() bool {
	if sms.ActorByte(Actors, 2) < 12 {
		return false
	}
	// Three header bytes precede the eight-byte entity records.
	directory := uint16(3)
	for count := sms.ActorByte(Actors, 0); count > 0; count-- {
		directory = directory + 8
	}
	for i := uint8(0); i < 12; i++ {
		offset := uint16(sms.ActorByte(Actors, directory+1))
		for bit := uint8(0); bit < 8; bit++ {
			offset = offset + offset
		}
		offset = offset + uint16(sms.ActorByte(Actors, directory))
		if sms.ActorByte(Actors, offset) != 2 {
			return false
		}
		heads[i] = sms.ActorByte(Actors, offset+3)
		bodies[i] = sms.ActorByte(Actors, offset+6)
		directory = directory + 2
	}
	return true
}

func pixels(cell uint8) uint8 {
	cell = cell + cell
	cell = cell + cell
	return cell + cell
}

// Each pair animates the spray and ripples above the fixed lower basin.
var fountainFrames = [4]uint16{27, 83, 85, 87}

// Opposite phases keep paired torches from flickering in unison.
// Replace the two shared patterns without changing map attributes.
var flameFrames = [4]uint16{163, 176, 177, 178}

func animateTorches(frame uint8) {
	sms.UploadTile(163, VillageTiles, flameFrames[frame])
	sms.UploadTile(177, VillageTiles, flameFrames[(frame+2)&3])
}

// The hem rises and falls behind the body, independently of the stride.
var capeFrames = [4]uint8{89, 90, 91, 90}

const (
	villageRoom  = 0
	forestRoom   = 1
	dungeonRoom  = 2
	chamberRoom  = 3
	cityRoom     = 4
	cityDoor     = 13*columns + 28
	cityGate     = 23*columns + 15
	carving      = 5*columns + 7
	stairs       = 20*columns + 15
	arch         = 14*columns + 28
	landing      = 16 * columns
	floorStar    = landing + 12
	firstStone   = landing + 14
	stonePattern = 179
)

var currentRoom uint8
var trailOpen bool
var stonesOpen bool
var passageOpen bool

// A cast can reveal one landmark when the star blooms.
const (
	revealRoots  = 1
	revealBridge = 2
	revealDoor   = 3
)

var pendingReveal uint8

// A short fade keeps crossing the fountain boundary from clicking.
// Fifteen is the fully released state, including on arrival in the village.
var waterFade uint8 = 15

func roomAudio(x, y uint8) {
	if currentRoom == villageRoom && x >= 96 && x <= 152 && y >= 96 && y <= 136 {
		if waterFade == 15 {
			sms.StartAmbience(Fountain)
		}
		if waterFade > 0 {
			waterFade--
			sms.SetAmbienceAttenuation(waterFade)
		}
	} else if waterFade < 15 {
		waterFade++
		if waterFade == 15 {
			sms.StopAmbience()
		} else {
			sms.SetAmbienceAttenuation(waterFade)
		}
	}
	sms.StepAudio()
}

// The keeper stands one step south of the east half of the hall doorway.
const (
	keeper       = 10*columns + 16
	brazier      = 14*columns + 4
	scribe       = 12*columns + 22
	bellringer   = 12*columns + 24
	roadside     = 15*columns + 24
	ringerSlot   = 155 // The forest guard shares the first slot with the city bellringer.
	glyphBase    = 97  // space followed by A–Z
	lineWidth    = 28
	hint         = 2 * lineWidth
	early        = 3 * lineWidth
	learned      = 4 * lineWidth
	gateHint     = 5 * lineWidth
	inscription  = 6 * lineWidth
	answer       = 7 * lineWidth
	tabletLine   = 8 * lineWidth
	rescue       = 9 * lineWidth
	bellHint     = 10 * lineWidth
	ringTwice    = 11 * lineWidth
	callLine     = 12 * lineWidth
	replyLine    = 13 * lineWidth
	confession   = 14 * lineWidth
	request      = 15 * lineWidth
	safe         = 16 * lineWidth
	heard        = 17 * lineWidth
	ringAgain    = heard + lineWidth
	listLine     = ringAgain + lineWidth
	velisList    = listLine + lineWidth
	firePage     = velisList + lineWidth
	fireNote     = firePage + lineWidth
	litBowl      = fireNote + lineWidth
	coldBowl     = litBowl + lineWidth
	ash          = coldBowl + lineWidth
	ivyHint      = ash + lineWidth
	lastNames    = ivyHint + lineWidth
	names        = lastNames + lineWidth
	askKeeper    = names + lineWidth
	controls     = askKeeper + lineWidth
	aloud        = controls + lineWidth
	private      = aloud + lineWidth
	reading      = private + lineWidth
	quiet        = reading + lineWidth
	publicReply  = quiet + lineWidth
	privateReply = publicReply + lineWidth
	signal       = privateReply + lineWidth
	greeting     = signal + speechSize
	speechSize   = 3 * lineWidth // Speaker and two lines of speech.
	taunt        = greeting + 3*speechSize
	warning      = taunt + 3*speechSize
	restore      = warning + speechSize
	tablet       = 9*columns + 24
	windRow      = 9
	windColumn   = 25
	windPage     = windRow*columns + windColumn

	pedestal    = (pageRow+1)*columns + pageColumn
	gatePattern = 64
	letters     = 124
	spark       = 129
	glint       = 130
	star        = 131
	burst       = 132
	embers      = 133
)

var lines = [restore]uint8{
	// TAKE THIS GRIMOIRE
	0, 0, 0, 0, 0, 20, 1, 11, 5, 0, 20, 8, 9, 19, 0, 7, 18, 9, 13, 15, 9, 18, 5, 0, 0, 0, 0, 0,
	// EVERY PAGE IS BLANK
	0, 0, 0, 0, 5, 22, 5, 18, 25, 0, 16, 1, 7, 5, 0, 9, 19, 0, 2, 12, 1, 14, 11, 0, 0, 0, 0, 0,
	// FIND THE PAGE TO THE WEST
	0, 6, 9, 14, 4, 0, 20, 8, 5, 0, 16, 1, 7, 5, 0, 20, 15, 0, 20, 8, 5, 0, 23, 5, 19, 20, 0, 0,
	// BRING A BOOK FROM THE HALL
	0, 2, 18, 9, 14, 7, 0, 1, 0, 2, 15, 15, 11, 0, 6, 18, 15, 13, 0, 20, 8, 5, 0, 8, 1, 12, 12, 0,
	// LIGHT LEARNED  BUTTON TWO
	0, 12, 9, 7, 8, 20, 0, 12, 5, 1, 18, 14, 5, 4, 0, 0, 2, 21, 20, 20, 15, 14, 0, 20, 23, 15, 0, 0,
	// CAST LIGHT AT THE EAST GATE
	3, 1, 19, 20, 0, 12, 9, 7, 8, 20, 0, 1, 20, 0, 20, 8, 5, 0, 5, 1, 19, 20, 0, 7, 1, 20, 5, 0,
	// VELIS  THE FOURTH KINGDOM
	0, 22, 5, 12, 9, 19, 0, 0, 20, 8, 5, 0, 6, 15, 21, 18, 20, 8, 0, 11, 9, 14, 7, 4, 15, 13, 0, 0,
	// I ERASED VELIS TO HIDE YOU
	0, 9, 0, 5, 18, 1, 19, 5, 4, 0, 22, 5, 12, 9, 19, 0, 20, 15, 0, 8, 9, 4, 5, 0, 25, 15, 21, 0,
	// VELIS SENT ONE CHILD AWAY
	0, 22, 5, 12, 9, 19, 0, 19, 5, 14, 20, 0, 15, 14, 5, 0, 3, 8, 9, 12, 4, 0, 1, 23, 1, 25, 0, 0,
	// I CARRIED YOU OUT OF VELIS
	0, 9, 0, 3, 1, 18, 18, 9, 5, 4, 0, 25, 15, 21, 0, 15, 21, 20, 0, 15, 6, 0, 22, 5, 12, 9, 19, 0,
	// TELL VELIS YOU ARE SAFE
	0, 0, 20, 5, 12, 12, 0, 22, 5, 12, 9, 19, 0, 25, 15, 21, 0, 1, 18, 5, 0, 19, 1, 6, 5, 0, 0, 0,
	// CAST WIND AT THE BELL TWICE
	3, 1, 19, 20, 0, 23, 9, 14, 4, 0, 1, 20, 0, 20, 8, 5, 0, 2, 5, 12, 12, 0, 20, 23, 9, 3, 5, 0,
	// ONE RING ASKS IF YOU ARRIVED
	15, 14, 5, 0, 18, 9, 14, 7, 0, 1, 19, 11, 19, 0, 9, 6, 0, 25, 15, 21, 0, 1, 18, 18, 9, 22, 5, 4,
	// TWO RINGS MEAN YOU ARE SAFE
	20, 23, 15, 0, 18, 9, 14, 7, 19, 0, 13, 5, 1, 14, 0, 25, 15, 21, 0, 1, 18, 5, 0, 19, 1, 6, 5, 0,
	// I CUT THE ROPE
	0, 0, 0, 0, 0, 0, 0, 9, 0, 3, 21, 20, 0, 20, 8, 5, 0, 18, 15, 16, 5, 0, 0, 0, 0, 0, 0, 0,
	// THE KEEPER ASKED ME TO
	0, 0, 0, 20, 8, 5, 0, 11, 5, 5, 16, 5, 18, 0, 1, 19, 11, 5, 4, 0, 13, 5, 0, 20, 15, 0, 0, 0,
	// NOW VELIS KNOWS YOU ARE SAFE
	14, 15, 23, 0, 22, 5, 12, 9, 19, 0, 11, 14, 15, 23, 19, 0, 25, 15, 21, 0, 1, 18, 5, 0, 19, 1, 6, 5,
	// I HEARD YOUR TWO RINGS
	0, 0, 0, 9, 0, 8, 5, 1, 18, 4, 0, 25, 15, 21, 18, 0, 20, 23, 15, 0, 18, 9, 14, 7, 19, 0, 0, 0,
	// RING IT ONCE MORE WITH WIND
	18, 9, 14, 7, 0, 9, 20, 0, 15, 14, 3, 5, 0, 13, 15, 18, 5, 0, 23, 9, 20, 8, 0, 23, 9, 14, 4, 0,
	// THE IVY HIDES THE LAST NAMES
	20, 8, 5, 0, 9, 22, 25, 0, 8, 9, 4, 5, 19, 0, 20, 8, 5, 0, 12, 1, 19, 20, 0, 14, 1, 13, 5, 19,
	// THESE NAMES ARE FROM VELIS
	0, 20, 8, 5, 19, 5, 0, 14, 1, 13, 5, 19, 0, 1, 18, 5, 0, 6, 18, 15, 13, 0, 22, 5, 12, 9, 19, 0,

	// FIRE PAGE  LIGHT THIS BOWL
	0, 6, 9, 18, 5, 0, 16, 1, 7, 5, 0, 0, 12, 9, 7, 8, 20, 0, 20, 8, 9, 19, 0, 2, 15, 23, 12, 0,
	// BURN IVY TO REVEAL THE NAMES
	2, 21, 18, 14, 0, 9, 22, 25, 0, 20, 15, 0, 18, 5, 22, 5, 1, 12, 0, 20, 8, 5, 0, 14, 1, 13, 5, 19,
	// GATE MARK  BURN IVY AT HOME
	7, 1, 20, 5, 0, 13, 1, 18, 11, 0, 0, 2, 21, 18, 14, 0, 9, 22, 25, 0, 1, 20, 0, 8, 15, 13, 5, 0,
	// LIGHT SHOWS ASH  TRY FIRE
	0, 12, 9, 7, 8, 20, 0, 19, 8, 15, 23, 19, 0, 1, 19, 8, 0, 0, 20, 18, 25, 0, 6, 9, 18, 5, 0, 0,
	// WIND STIRS ASH  TRY FIRE
	0, 0, 23, 9, 14, 4, 0, 19, 20, 9, 18, 19, 0, 1, 19, 8, 0, 0, 20, 18, 25, 0, 6, 9, 18, 5, 0, 0,
	// FACE THE IVY AND CAST FIRE
	0, 6, 1, 3, 5, 0, 20, 8, 5, 0, 9, 22, 25, 0, 1, 14, 4, 0, 3, 1, 19, 20, 0, 6, 9, 18, 5, 0,
	// LAST IN THE LIST
	0, 0, 0, 0, 0, 0, 12, 1, 19, 20, 0, 9, 14, 0, 20, 8, 5, 0, 12, 9, 19, 20, 0, 0, 0, 0, 0, 0,
	// THE KEEPER AND A CHILD
	0, 0, 0, 20, 8, 5, 0, 11, 5, 5, 16, 5, 18, 0, 1, 14, 4, 0, 1, 0, 3, 8, 9, 12, 4, 0, 0, 0,
	// ASK THE KEEPER ABOUT US
	0, 0, 1, 19, 11, 0, 20, 8, 5, 0, 11, 5, 5, 16, 5, 18, 0, 1, 2, 15, 21, 20, 0, 21, 19, 0, 0, 0,
	// Z NEXT X CONFIRM DOWN LEAVE
	26, 0, 14, 5, 24, 20, 0, 24, 0, 3, 15, 14, 6, 9, 18, 13, 0, 4, 15, 23, 14, 0, 12, 5, 1, 22, 5, 0,
	// READ ALOUD TO THE VILLAGE
	0, 18, 5, 1, 4, 0, 1, 12, 15, 21, 4, 0, 20, 15, 0, 20, 8, 5, 0, 22, 9, 12, 12, 1, 7, 5, 0, 0,
	// KEEP PRIVATE FOR FAMILIES
	0, 11, 5, 5, 16, 0, 16, 18, 9, 22, 1, 20, 5, 0, 6, 15, 18, 0, 6, 1, 13, 9, 12, 9, 5, 19, 0, 0,
	// HEAR THE NAMES OF VELIS
	0, 0, 8, 5, 1, 18, 0, 20, 8, 5, 0, 14, 1, 13, 5, 19, 0, 15, 6, 0, 22, 5, 12, 9, 19, 0, 0, 0,
	// I WILL HELP EACH FAMILY
	0, 0, 9, 0, 23, 9, 12, 12, 0, 8, 5, 12, 16, 0, 5, 1, 3, 8, 0, 6, 1, 13, 9, 12, 25, 0, 0, 0,
	// NOW ALL CAN REMEMBER THEM
	0, 14, 15, 23, 0, 1, 12, 12, 0, 3, 1, 14, 0, 18, 5, 13, 5, 13, 2, 5, 18, 0, 20, 8, 5, 13, 0, 0,
	// THANK YOU FOR KEEPING TRUST
	20, 8, 1, 14, 11, 0, 25, 15, 21, 0, 6, 15, 18, 0, 11, 5, 5, 16, 9, 14, 7, 0, 20, 18, 21, 19, 20, 0,
	// LADY
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 12, 1, 4, 25, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// I RANG THE BELL THAT NIGHT
	0, 9, 0, 18, 1, 14, 7, 0, 20, 8, 5, 0, 2, 5, 12, 12, 0, 20, 8, 1, 20, 0, 14, 9, 7, 8, 20, 0,
	// TO ASK IF YOU GOT HOME SAFE
	20, 15, 0, 1, 19, 11, 0, 9, 6, 0, 25, 15, 21, 0, 7, 15, 20, 0, 8, 15, 13, 5, 0, 19, 1, 6, 5, 0,

	// LADY
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 12, 1, 4, 25, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// AT LAST THE SON OF VELIS HAS
	1, 20, 0, 12, 1, 19, 20, 0, 20, 8, 5, 0, 19, 15, 14, 0, 15, 6, 0, 22, 5, 12, 9, 19, 0, 8, 1, 19,
	// RETURNED AFTER SO MANY YEARS
	18, 5, 20, 21, 18, 14, 5, 4, 0, 1, 6, 20, 5, 18, 0, 19, 15, 0, 13, 1, 14, 25, 0, 25, 5, 1, 18, 19,

	// TRAVELER
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20, 18, 1, 22, 5, 12, 5, 18, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// I HAVE JUST RECEIVED
	0, 0, 0, 0, 9, 0, 8, 1, 22, 5, 0, 10, 21, 19, 20, 0, 18, 5, 3, 5, 9, 22, 5, 4, 0, 0, 0, 0,
	// MY GRIMOIRE
	0, 0, 0, 0, 0, 0, 0, 0, 13, 25, 0, 7, 18, 9, 13, 15, 9, 18, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0,

	// TRAVELER
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 20, 18, 1, 22, 5, 12, 5, 18, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// AND I AM IN SEARCH
	0, 0, 0, 0, 0, 1, 14, 4, 0, 9, 0, 1, 13, 0, 9, 14, 0, 19, 5, 1, 18, 3, 8, 0, 0, 0, 0, 0,
	// OF MY PAST
	0, 0, 0, 0, 0, 0, 0, 0, 0, 15, 6, 0, 13, 25, 0, 16, 1, 19, 20, 0, 0, 0, 0, 0, 0, 0, 0, 0,

	// DEMON
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 5, 13, 15, 14, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// YOU FOOLISH TRAVELER
	0, 0, 0, 0, 25, 15, 21, 0, 6, 15, 15, 12, 9, 19, 8, 0, 20, 18, 1, 22, 5, 12, 5, 18, 0, 0, 0, 0,
	// HA  HA  HA
	0, 0, 0, 0, 0, 0, 0, 0, 0, 8, 1, 0, 0, 8, 1, 0, 0, 8, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0,

	// DEMON
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 5, 13, 15, 14, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// IT SEEMS YOU HAVE COME
	0, 0, 0, 9, 20, 0, 19, 5, 5, 13, 19, 0, 25, 15, 21, 0, 8, 1, 22, 5, 0, 3, 15, 13, 5, 0, 0, 0,
	// SEEKING YOUR OWN END
	0, 0, 0, 0, 19, 5, 5, 11, 9, 14, 7, 0, 25, 15, 21, 18, 0, 15, 23, 14, 0, 5, 14, 4, 0, 0, 0, 0,

	// DEMON
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 5, 13, 15, 14, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// NO ONE WHO HAS ENTERED THIS
	14, 15, 0, 15, 14, 5, 0, 23, 8, 15, 0, 8, 1, 19, 0, 5, 14, 20, 5, 18, 5, 4, 0, 20, 8, 9, 19, 0,
	// ROOM HAS EVER LEFT ALIVE
	0, 0, 18, 15, 15, 13, 0, 8, 1, 19, 0, 5, 22, 5, 18, 0, 12, 5, 6, 20, 0, 1, 12, 9, 22, 5, 0, 0,

	// LADY
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 12, 1, 4, 25, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// GO BACK
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 15, 0, 2, 1, 3, 11, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	// I DONT WANNA HURT YOU
	0, 0, 0, 9, 0, 4, 15, 14, 20, 0, 23, 1, 14, 14, 1, 0, 8, 21, 18, 20, 0, 25, 15, 21, 0, 0, 0, 0,
}

// Update a few cells per frame so the score and ambient animations keep going.
var panel uint16
var cursor uint8
var talking bool
var hasBook bool
var held bool
var castHeld bool
var hasLight bool
var hasWind bool
var learningWind bool
var windSelected bool
var hasFire bool
var fireSelected bool
var burning bool
var turning uint8
var tolls uint8
var ringing bool
var confessed bool
var revealed bool
var uncovered, explained bool
var decision uint8

const (
	publicList = 1
	familyList = 2
	stone      = scribe + 2
	hallReader = 11*columns + 14
)

func drawReader() {
	sms.SetBackgroundTile(11, 22, 0)
	sms.SetBackgroundTile(12, 22, 0)
	sms.SetBackgroundTile(10, 14, 427)
	sms.SetBackgroundTile(11, 14, 428)
}

func facingReader(position uint16, facing uint8, reader uint16) bool {
	return facing == north && position == reader+columns || facing == east && position == reader-1 || facing == west && position == reader+1
}

var readTablet bool
var flash uint8
var litLetters uint16

// Six four-frame poses. The side sparks rise from the shoulders and
// remain visible when the arch covers the star above the traveler.
var castStep uint8
var lightCore = [6]uint8{glint, star, spark, burst, star, embers}
var lightSides = [6]uint8{glint, glint, star, spark, star, glint}
var lightSpread = [6]uint8{6, 8, 10, 12, 13, 14}
var lightRise = [6]uint8{2, 4, 6, 8, 10, 12}
var windSpread = [6]uint8{6, 11, 18, 27, 37, 48}
var windRise = [6]uint8{5, 9, 12, 11, 7, 4}

// The lit letters are only ever copied from ROM into the gate. Their
// video slots can hold the rescued lady even when the whole mural is visible.
const (
	ladySlot  = letters
	ladySheet = 322
	shade     = 213 // The fight borrows 32 patterns from the covered mural.
	hem       = 385
)

var clearing bool
var possession uint8

// Load one sprite per update beyond the end of the visible list. The
// transition and final pose start after the terminators at 12 and 19.
var poseX = [18]uint8{116, 124, 116, 124, 116, 124, 112, 120, 128, 112, 120, 128, 112, 120, 128, 112, 120, 128}
var poseY = [18]uint8{96, 96, 104, 104, 112, 112, 88, 88, 88, 96, 96, 96, 104, 104, 104, 112, 112, 112}

// A page occupies the three rows below the stair. Clear the previous
// speaker's words before writing the next page. Restoring map attributes
// costs more than drawing text, so restore only one column per update.
func chamberSpeech() {
	if panel == restore {
		col := 2 + cursor
		sms.RestoreMapTile(21, col, ChamberMap)
		sms.RestoreMapTile(22, col, ChamberMap)
		sms.RestoreMapTile(23, col, ChamberMap)
		cursor++
		return
	}
	if !clearing && panel == taunt && cursor == 0 {
		sms.SetSprite(4, 172, 101, shade)
	}
	for i := uint8(0); i < 2; i++ {
		col := 2 + cursor
		if clearing {
			sms.SetBackgroundTile(21, col, glyphBase)
			sms.SetBackgroundTile(22, col, glyphBase)
			sms.SetBackgroundTile(23, col, glyphBase)
		} else {
			at := panel + uint16(cursor)
			sms.SetBackgroundTile(21, col, glyphBase+uint16(lines[at]))
			sms.SetBackgroundTile(22, col, glyphBase+uint16(lines[at+lineWidth]))
			bottom := at + 2*lineWidth
			if panel == signal && tolls == 2 {
				bottom = heard + uint16(cursor)
			}
			sms.SetBackgroundTile(23, col, glyphBase+uint16(lines[bottom]))
		}
		cursor++
	}
	if clearing && cursor == lineWidth {
		clearing = false
		cursor = 0
	}
}

// Keep her feet at the center of the aisle. The larger poses grow upward.
func chamberScene(entering bool, x uint8) {
	if entering {
		possession = 0
		panel = greeting
		clearing = false
		cursor = 0
		talking = true
		if !rescued {
			showLady(116)
		} else {
			showLady(144)
			talking = false
			cursor = lineWidth
		}
		return
	}
	// Time the player's reading of the demon's threat and final warning.
	// Replay the same button intervals independently of cartridge boot time.
	if panel >= taunt && panel < restore {
		seed++
	}
	if cursor < lineWidth {
		chamberSpeech()
		return
	}
	if ladyBlink != 0 {
		// Blink in place before the next volley or the final escape.
		// Replace the hovering demon in slot 8 with the end of the list.
		// Clearing that stop shows the lady again without the demon.
		if ladyBlink == hitFrames {
			sms.HideSprite(4) // The opening has closed.
		}
		ladyBlink--
		if ladyBlink&blinkBit != 0 {
			sms.SetSpriteCount(8)
		} else {
			sms.HideSprite(8)
		}
		return
	}
	if fleeing != 0 {
		escape()
		return
	}
	if rescued {
		if panel == restore {
			talking = false
		}
		return
	}
	if !talking {
		drawBattle(x)
		return
	}
	if panel != restore {
		return
	}
	possession++
	n := possession
	if n <= 18 {
		slot := 12 + n
		if n > 6 {
			slot++
		}
		sms.SetSprite(slot, poseX[n-1], poseY[n-1], shade+n)
	}
	if n >= 8 && n <= 32 {
		// After her warning, the shadow flies into the lady's face.
		sms.SetSprite(4, 188-n-n, 101, shade)
	} else if n == 33 {
		sms.HideSprite(4)
		for i := uint8(8); i <= 12; i++ {
			sms.HideSprite(i)
		}
		sms.SetSpriteCount(19)
	} else if n == 49 {
		for i := uint8(13); i <= 19; i++ {
			sms.HideSprite(i)
		}
		sms.SetSpriteCount(32)
		beat = 0
		cycles = 0
		hits = 0
		fatigue = 0
		talking = false
	}
}

// Hold the first transformation for 64 updates. Each repeating attack
// spans beats 64–223. Only the third proceeds to the 120-update rest.
const (
	orb     = shade + 19
	rain    = 64
	appear  = 144
	lash    = 176
	strike  = 188
	retract = 200
	vanish  = 212
	rest    = 224
)

const blinkBit = 4 // Alternate four updates hidden and four visible after damage.
const hitFrames = 24

var beat, cycles, hits, fatigue uint8
var ladyBlink uint8
var westOrb, eastOrb uint8
var aim, drop, ladyX, ladyY, seed uint8
var fleeing uint8
var rescued bool
var curtainOpen bool
var opening, sweep uint8
var spellDue bool

// The loose hem moves first. Each pair of folds above it leaves the
// center a little later, with the last row still hanging from the rod.
var foldDelay = [8]uint8{0, 0, 0, 1, 1, 2, 2, 3}

func drawCurtain() {
	if opening <= 8 {
		// Lift the gold trim in a wave out from the moving center seam.
		if opening&1 != 0 {
			sms.UploadTile(hem-uint16(sweep), VillageTiles, hem-3+uint16(sweep))
			sweep++
		}
		if opening == 8 {
			sweep = 0
		}
	} else if opening <= 96 {
		line := (opening - 9) & 7
		gap := sweep - foldDelay[line]
		if gap < 8 {
			sms.RestoreMapTile(10-line, 15-gap, MuralMap)
			sms.RestoreMapTile(10-line, 16+gap, MuralMap)
		}
		if line == 7 {
			sweep++
		}
	} else if opening == 97 {
		// The last fold is gone. Open the arch to the right of the mural.
		sms.PlayCue(OpenPassage)
		sms.RestoreMapTile(10, 28, MuralMap)
	} else if opening == 105 {
		sms.RestoreMapTile(11, 28, MuralMap)
	} else if opening == 113 {
		sms.RestoreMapTile(12, 28, MuralMap)
		curtainOpen = true
		opening = 0
		return
	}
	opening++
}

func showLady(x uint8) {
	sms.SetSprite(8, x, 104, ladySlot)
	sms.SetSprite(9, x+8, 104, ladySlot+1)
	sms.SetSprite(10, x, 112, ladySlot+2)
	sms.SetSprite(11, x+8, 112, ladySlot+3)
	sms.SetSpriteCount(12)
}

// The central floor is open from columns 9 through 22. Leave space
// around each landing for the dress, extended hair and a sidestep.
var landingX = [16]uint8{80, 104, 136, 160, 120, 88, 160, 112, 144, 80, 128, 152, 96, 112, 136, 160}
var landingY = [16]uint8{112, 112, 112, 112, 128, 128, 128, 128, 144, 144, 144, 144, 152, 152, 152, 152}

// Each left/right pair shares a distance from the center. Stagger the
// six pairs to make sharp bends with just two hair sprites per scanline.
var whipReach = [12]uint8{15, 15, 19, 19, 24, 24, 21, 21, 20, 20, 24, 24}

// Heights above her feet. Linger at each end of the four-pixel rise.
var shadowHeight = [16]uint8{24, 24, 25, 25, 26, 27, 27, 28, 28, 28, 27, 27, 26, 25, 25, 24}
var hoverStep uint8

func drawOpening() {
	if fatigue&3 != 0 {
		return
	}
	mark := uint8(star)
	if fatigue&4 != 0 {
		mark = glint
	}
	sms.SetSprite(4, ladyX, ladyY-32, mark)
	// The first orb takes this slot back when the opening expires.
	sms.SetSprite(8, ladyX+12, ladyY-shadowHeight[hoverStep], shade)
	hoverStep = (hoverStep + 1) & 15
}

func drawBattle(x uint8) {
	if fatigue != 0 {
		drawOpening()
		return
	}
	beat++
	if beat == rest && cycles < 3 {
		beat = rain
	}
	if beat == rain {
		cycles++
		aim = (x + 4) & 248
		// Advance a full-period byte generator seeded by dialogue timing.
		twice := seed + seed
		seed = twice + twice + seed + 37
		ladyX = landingX[seed&15]
		ladyY = landingY[seed&15]
		westOrb = aim - 32
		if aim < 56 {
			westOrb = aim + 176
		}
		eastOrb = aim + 32
		if aim > 192 {
			eastOrb = aim - 176
		}
		sms.HideSprite(4)
		sms.SetSpriteCount(11)
	}
	if beat < rain {
		return
	}
	if beat < appear {
		// Aim at the lane occupied at the start of the fall. The two
		// flanking orbs wrap around the edges of the walkable floor.
		drop = beat + beat - 112
		sms.SetSprite(8, aim, drop, orb)
		sms.SetSprite(9, westOrb, drop, orb)
		sms.SetSprite(10, eastOrb, drop, orb)
		if beat >= rain+12 && beat < rain+24 {
			// Prepare one part per frame behind the sprite terminator.
			i := beat - (rain + 12)
			sms.SetSprite(20+i, ladyX+poseX[i+6]-120, ladyY+poseY[i+6]-112, shade+7+i)
		}
	} else if beat == appear {
		for i := uint8(8); i <= 11; i++ {
			sms.HideSprite(i)
		}
		sms.SetSpriteCount(32)
	} else if beat > lash && beat <= strike && beat&1 == 0 {
		// Add one row every two updates. The tips land on the first damaging beat.
		pair := beat - (lash + 2)
		reach := whipReach[pair]
		dy := pair + pair
		y := ladyY - 24 + dy + dy
		sms.SetSprite(32+pair, ladyX-reach, y, orb+1+pair)
		sms.SetSprite(33+pair, ladyX+reach, y, orb+2+pair)
		sms.SetSpriteCount(34 + pair)
	} else if beat >= retract && beat < vanish && beat&1 == 0 {
		sms.SetSpriteCount(42 - (beat - retract))
	} else if beat == vanish {
		sms.SetSpriteCount(8)
	} else if beat > vanish && beat <= vanish+6 && cycles == 3 {
		// While hidden, shrink back to the intermediate possession pose.
		i := beat - vanish - 1
		sms.SetSprite(20+i, ladyX+poseX[i]-120, ladyY+poseY[i]-112, shade+1+i)
	} else if beat == rest {
		sms.SetSpriteCount(26)
		fatigue = 120
		hoverStep = 0
		drawOpening()
	}
}

// Resolve contact against the positions just displayed. One fresh Light
// cast spends the whole opening, even if the player keeps tapping X.
func battle(x, y uint8) bool {
	if fatigue != 0 {
		fatigue--
		if flash == 24 && !windSelected && !fireSelected && x-ladyX+24 <= 48 && y-ladyY+24 <= 48 {
			// Replace the queued cast before the first blink reaches the screen.
			sms.PlayCue(LightHit)
			hits++
			ladyBlink = hitFrames
			fatigue = 0
			if hits == 3 {
				fleeing = 1
				talking = true
				return false
			}
		}
		if fatigue == 0 {
			cycles = 0
			beat = rain - 1
		}
	} else if grace == 0 {
		// Strike three tiles to either side of the hem and two tiles
		// up or down, including the corners. Allow three pixels mid-step.
		if beat >= rain && beat < appear && y-drop+6 <= 12 && (x-aim+6 <= 12 || x-westOrb+6 <= 12 || x-eastOrb+6 <= 12) ||
			beat >= strike && beat < retract && x-ladyX+27 <= 54 && y-ladyY+19 <= 38 {
			return takeDamage()
		}
	}
	return false
}

func escape() {
	if fleeing == 1 {
		showLady(116)
	}
	if fleeing <= 56 {
		sms.SetSprite(4, 120+fleeing+fleeing, 104-fleeing, shade)
		// Restore one hidden pattern per update. The fleeing demon keeps
		// the first slot until it is off screen.
		if fleeing < 32 {
			pattern := shade + fleeing
			sms.UploadTile(uint16(pattern), VillageTiles, uint16(pattern))
		}
	} else if fleeing == 57 {
		sms.HideSprite(4)
		sms.UploadTile(shade, VillageTiles, shade)
		sms.StartAmbience(Ruins)
	} else if fleeing == 72 {
		showLady(144)
		rescued = true
		fleeing = 0
		panel = signal
		cursor = 0
		return
	}
	fleeing++
}

// The two stars use the page and moth sprites, both free in the city.
// On the second toll the bellringer steps south, one pixel per update.
// Reentering the city restores his destination without replaying the walk.
func drawReply() {
	sms.SetSprite(2, 21*8, 9*8, spark)
	if tolls == 2 {
		if flash == 24 || !ringing {
			sms.SetSprite(4, 22*8, 9*8, spark)
			sms.RestoreMapTile(11, 24, CityGround)
			sms.RestoreMapTile(12, 24, CityGround)
			sms.SetSpriteCount(10)
		}
		y := uint8(15 * 8)
		if ringing {
			y = y + 1 - flash
		}
		sms.SetSprite(8, 24*8, y-8, ringerSlot)
		sms.SetSprite(9, 24*8, y, ringerSlot+1)
	}
	if flash == 1 {
		ringing = false
	}
}

func drawCast(x, y uint8) {
	if flash == 0 {
		if currentRoom == chamberRoom || currentRoom == cityRoom && tolls == 2 {
			sms.HideSprite(5)
			sms.HideSprite(6)
			sms.HideSprite(7)
		} else {
			sms.SetSpriteCount(5)
		}
		return
	}
	spread := lightSpread[castStep]
	rise := lightRise[castStep]
	side := lightSides[castStep]
	if windSelected {
		spread = windSpread[castStep]
		rise = windRise[castStep]
		side = pagePattern
		sms.HideSprite(5)
	} else if fireSelected {
		side = firePattern
		sms.HideSprite(5)
	} else if y >= 16 {
		sms.SetSprite(5, x, y-16, lightCore[castStep])
	} else {
		sms.HideSprite(5)
	}
	if x >= spread && y >= rise {
		sms.SetSprite(6, x-spread, y-rise, side)
	} else {
		sms.HideSprite(6)
	}
	if x <= 248-spread && y >= rise {
		sms.SetSprite(7, x+spread, y-rise, side)
	} else {
		sms.HideSprite(7)
	}
	if currentRoom != chamberRoom && !(currentRoom == cityRoom && tolls == 2) {
		sms.SetSpriteCount(8)
	}
	advanceCast()
}

func advanceCast() {
	flash--
	if flash&3 == 0 {
		castStep++
	}
}

func interact(position uint16, facing uint8) bool {
	if currentRoom == dungeonRoom {
		if facing != north {
			return false
		}
		if position == windPage+columns && readTablet && !hasWind {
			hasWind = true
			learningWind = true
			sms.RestoreMapTile(windRow, windColumn, DungeonMap)
			sms.PlayCue(PageChime)
			panel = callLine
			return true
		}
		if position != tablet+columns {
			return false
		}
		if !readTablet {
			// The lintel glows, but only Light can open the passage.
			sms.SetBackgroundTile(2, 7, 203)
			sms.SetBackgroundTile(windRow, windColumn, pagePattern)
			readTablet = true
		}
		panel = tabletLine
		return true
	}
	if currentRoom == chamberRoom && rescued && facing == north && position-(15*columns+18) < 2 {
		panel = signal
		return true
	}
	if currentRoom == cityRoom {
		if position == brazier+columns && facing == north && !hasFire {
			hasFire = true
			panel = firePage
			sms.RestoreMapTile(13, 4, CityMap)
			return true
		}
		if facing == north && tolls == 2 && position == roadside+columns {
			panel = confession
			if confessed {
				panel = safe
			}
			return true
		}
		if position == bellringer+columns && facing == north && tolls < 2 {
			panel = bellHint
			return true
		}
		return false
	}
	if currentRoom != villageRoom {
		return false
	}
	// The stone stays readable even after the scribe moves to the hall.
	if decision == publicList && facingReader(position, facing, hallReader) {
		panel = reading
		return true
	}
	if facing == north && position == stone+columns || decision != publicList && facingReader(position, facing, scribe) {
		panel = listLine
		if uncovered {
			panel = names
			if decision == familyList && position != stone+columns {
				panel = quiet
			}
		} else if hasFire {
			panel = ivyHint
		} else if revealed {
			panel = velisList
		}
		return true
	}
	if position == keeper+columns && facing == north {
		panel = 0
		if readTablet {
			panel = rescue
		} else if revealed {
			panel = answer
		} else if hasLight {
			panel = gateHint
		} else if hasBook {
			panel = hint
		}
		return true
	}
	if hasLight {
		return false
	}
	if (position == pedestal+columns && facing == north) ||
		((position == pedestal-1 || position == pedestal-columns-1) && facing == east) ||
		((position == pedestal+1 || position == pedestal-columns+1) && facing == west) ||
		(position == pedestal-columns-columns && facing == south) {
		panel = early
		if hasBook {
			hasLight = true
			sms.PlayCue(PageChime)
			panel = learned
		}
		return true
	}
	return false
}

// Unsigned offsets below the start wrap past the span. A single comparison
// checks both ends of each range on the Z80.
func nearGate(position uint16) bool {
	col := position & (columns - 1)
	return col-26 <= 2 && position-13*columns < 4*columns
}

// Only the west approach can reach the faded marker before the reveal.
func nearTrail(position uint16) bool {
	col := position & (columns - 1)
	return col-(trailColumn-2) < 2 && position-(trailRow-1)*columns < 3*columns
}

func nearFloorStar(position uint16) bool {
	return position-(floorStar-1) <= 2 || position == floorStar-columns || position == floorStar+columns
}

func revealPassage() {
	sms.SetBackgroundTile(2, 7, 203)
	sms.SetBackgroundTile(3, 7, 204)
	sms.SetBackgroundTile(4, 7, 205)
}

func revealStones() {
	for col := uint8(14); col < 18; col++ {
		sms.SetBackgroundTile(16, col, stonePattern)
	}
}

func revealTrail() {
	sms.SetBackgroundTile(trailRow-1, trailColumn, litMarker)
	sms.SetBackgroundTile(trailRow-1, trailColumn+1, litMarker+1)
	sms.SetBackgroundTile(trailRow, trailColumn, 3)
	sms.SetBackgroundTile(trailRow, trailColumn+1, 4)
}

const turnFrames = 24

func restoreSpell() {
	// All three names use I in the second cell. Skip that write on page turns.
	sms.SetBackgroundTile(0, 6, glyphBase+9)
	drawSpell()
}

func drawSpell() {
	if fireSelected {
		sms.SetBackgroundTile(0, 5, glyphBase+6) // FIRE
		sms.SetBackgroundTile(0, 7, glyphBase+18)
		sms.SetBackgroundTile(0, 8, glyphBase+5)
		sms.SetBackgroundTile(0, 9, glyphBase)
	} else if windSelected {
		sms.SetBackgroundTile(0, 5, glyphBase+23) // WIND
		sms.SetBackgroundTile(0, 7, glyphBase+14)
		sms.SetBackgroundTile(0, 8, glyphBase+4)
		sms.SetBackgroundTile(0, 9, glyphBase)
	} else {
		sms.SetBackgroundTile(0, 5, glyphBase+12) // LIGHT
		sms.SetBackgroundTile(0, 7, glyphBase+7)
		sms.SetBackgroundTile(0, 8, glyphBase+8)
		sms.SetBackgroundTile(0, 9, glyphBase+20)
	}
}

func dialogue(position uint16, facing, remaining uint8) bool {
	down := sms.Button1Pressed()
	pressed := down && !held
	held = down
	cast := sms.Button2Pressed()
	freshCast := cast && !castHeld
	castHeld = cast
	if !talking {
		if opening != 0 || ringing {
			return true
		}
		// Consume presses while walking or casting. Starting a conversation
		// on top of a spell would also contend for the same video update.
		if remaining != 0 || flash != 0 {
			turning = 0
			return false
		}
		if freshCast && hasLight {
			turning = 0
			flash = 24
			castStep = 0
			if currentRoom == cityRoom && position == brazier+columns {
				panel = coldBowl
				if windSelected {
					sms.PlayCue(WindCast)
					panel = ash
				} else {
					sms.PlayCue(LightCast)
					if fireSelected {
						burning = true
						panel = litBowl
						sms.SetBackgroundTile(13, 4, firePattern)
					} else if burning {
						panel = litBowl
					}
				}
			} else if fireSelected && currentRoom == villageRoom && !uncovered && position == stone+columns && facing == north {
				sms.PlayCue(LightCast)
				uncovered = true
				sms.SetBackgroundTile(12, 24, 158)
				panel = lastNames
			} else if fireSelected {
				sms.PlayCue(LightCast)
				return false
			} else if windSelected {
				// Stand directly below either half of the cut rope.
				if currentRoom == cityRoom && position-(13*columns+21) < 2 && tolls < 2 {
					tolls++
					ringing = true
					sms.PlayCue(BellToll)
					return true
				}
				sms.PlayCue(WindCast)
				// The three carpet tiles at the head of the aisle.
				if currentRoom == chamberRoom && rescued && !curtainOpen && position-(13*columns+14) < 3 {
					opening = 1
					return true
				}
				return false
			} else {
				sms.PlayCue(LightCast)
				if currentRoom == forestRoom {
					if !trailOpen && nearTrail(position) {
						pendingReveal = revealRoots
					}
					return false
				}
				if currentRoom == dungeonRoom {
					if !stonesOpen && nearFloorStar(position) {
						pendingReveal = revealBridge
					} else if readTablet && !passageOpen && (position-(carving-1) <= 2 || position == carving+columns) {
						pendingReveal = revealDoor
					}
					return false
				}
				if currentRoom != villageRoom || revealed || !nearGate(position) {
					return false
				}
				revealed = true
				panel = inscription
			}
		} else if !pressed || !interact(position, facing) {
			// Only a fresh, unused press can start a hold. An interruption
			// consumes it, even if Z stays down after the interruption.
			if (hasWind || hasFire) && down && (pressed || turning > 0) && !cast &&
				!sms.UpPressed() && !sms.DownPressed() && !sms.LeftPressed() && !sms.RightPressed() {
				turning++
				if turning == turnFrames {
					turning = 0
					if windSelected {
						windSelected = false
						fireSelected = hasFire
					} else if fireSelected {
						fireSelected = false
					} else {
						windSelected = hasWind
						fireSelected = !hasWind
					}
					if currentRoom == chamberRoom {
						spellDue = true
					} else {
						drawSpell()
					}
				}
			} else {
				turning = 0
			}
			return false
		}
		talking = true
		cursor = 0
		if currentRoom == chamberRoom {
			return true
		}
	} else if currentRoom == chamberRoom {
		// Consume both buttons through the last pose, including held casts.
		if pressed && cursor == lineWidth && panel != restore {
			if panel == signal {
				panel = restore
			} else {
				panel = panel + speechSize
				if panel == restore {
					sms.StartAmbience(Battle)
				}
			}
			clearing = panel != restore
			cursor = 0
		}
		return true
	} else if cursor == lineWidth && (panel == aloud || panel == private) {
		// Never commit a held cast, the advance press or a partial line.
		if sms.DownPressed() {
			panel = restore
		} else if pressed {
			if panel == aloud {
				panel = private
			} else {
				panel = aloud
			}
		} else if freshCast {
			if panel == aloud {
				decision = publicList
				drawReader()
				panel = reading
			} else {
				decision = familyList
				panel = quiet
			}
		} else {
			return true
		}
		cursor = 0
	} else if pressed && cursor == lineWidth {
		if panel == answer {
			explained = true
			panel = restore
			if decision == publicList {
				panel = publicReply
			}
			if decision == familyList {
				panel = privateReply
			}
		} else if panel == lastNames || panel == reading {
			panel = names
		} else if panel == names && decision == 0 {
			panel = controls
			if !revealed {
				panel = gateHint
			} else if !explained {
				panel = askKeeper
			}
		} else if panel == controls {
			panel = aloud
		} else if panel == 0 {
			panel = lineWidth
			hasBook = true
		} else if panel == rescue && revealed {
			panel = answer
		} else if panel == learned || panel == rescue {
			panel = gateHint
		} else if panel == firePage {
			panel = fireNote
		} else if panel == bellHint {
			panel = ringTwice
			if tolls == 1 {
				panel = ringAgain
			}
		} else if panel == confession {
			panel = request
			confessed = true
		} else if panel == callLine {
			panel = replyLine
		} else {
			panel = restore
		}
		cursor = 0
	}
	if cursor == lineWidth {
		return true
	}
	// Test the panel once per pair. The gate can also upload a letter
	// pattern during this update.
	if panel == restore {
		for i := uint8(0); i < 2; i++ {
			if currentRoom == dungeonRoom {
				sms.RestoreMapTile(21, 2+cursor, DungeonMap)
			} else if currentRoom == cityRoom {
				sms.RestoreMapTile(21, 2+cursor, CityMap)
			} else {
				sms.RestoreMapTile(21, 2+cursor, Village)
			}
			cursor++
		}
		if cursor == lineWidth {
			talking = false
		}
	} else {
		at := panel + uint16(cursor)
		sms.SetBackgroundTile(21, 2+cursor, glyphBase+uint16(lines[at]))
		sms.SetBackgroundTile(21, 3+cursor, glyphBase+uint16(lines[at+1]))
		cursor = cursor + 2
	}
	return true
}

func onForestRoad(y uint8) bool {
	return y-15*8 <= 2*8
}

func passable(cell uint16) bool {
	if currentRoom == chamberRoom {
		if rescued && cell-(14*columns+18) < 2 {
			return false
		}
		return sms.EnvironmentFlags(ChamberTerrain, cell)&solid == 0
	}
	if currentRoom == dungeonRoom {
		if cell == windPage && readTablet && !hasWind {
			return false
		}
		if stonesOpen && cell-firstStone < 4 {
			return true
		}
		return sms.EnvironmentFlags(DungeonTerrain, cell)&solid == 0
	}
	if currentRoom == forestRoom {
		if trailOpen && (cell == trailStart || cell == trailStart+1) {
			return true
		}
		return sms.EnvironmentFlags(Trees, cell)&solid == 0
	}
	if currentRoom == cityRoom {
		if tolls == 2 {
			if cell == bellringer {
				return true
			}
			if cell == roadside {
				return false
			}
		}
		return sms.EnvironmentFlags(CityTerrain, cell)&solid == 0
	}
	if decision == publicList {
		if cell == scribe {
			return true
		}
		if cell == hallReader {
			return false
		}
	}
	return sms.EnvironmentFlags(Terrain, cell)&solid == 0
}

const (
	fruitRow    = 5
	fruitColumn = 24
	fullHeart   = 180
	emptyHeart  = 181
)

var lives uint8 = 3
var hearts uint8 = 3
var fruitTaken bool
var grace uint8
var healthChanged bool

// The bridge moth flies over the gap. Both paths take 176 updates each way.
var mothX, mothY, leftEdge, rightEdge, velocity, flight, stunned uint8
var bridgeY, bridgeVelocity, bridgeFlight, bridgeStun uint8

// A gust speeds up one patrol for the first 16 updates of the cast.
// Wings keep beating, and there is no stun or grace period after the push.
const gustFrames = 16

var pushX, pushY uint8

func pushMoth(x, y uint8) {
	// Widen x before subtracting: the forest patrol reaches the right edge.
	across := uint16(x)-uint16(mothX)+48 <= 96 && y-mothY+48 <= 96
	// Prefer the bridge from the crossing and the tablet from its approach.
	if currentRoom == dungeonRoom && x-16*8+48 <= 96 && y-bridgeY+48 <= 96 && (y >= 14*8 || !across) {
		bridgeStun = 0
		pushY = gustFrames
		bridgeVelocity = 1
		if bridgeY <= y {
			bridgeVelocity = 255
		}
	} else if across {
		stunned = 0
		pushX = gustFrames
		velocity = 1
		if mothX < x {
			velocity = 255
		}
	}
}

func pushed(pos, direction, low, high uint8) uint8 {
	if direction == 1 {
		if pos >= high-2 {
			return high
		}
		return pos + 2
	}
	if pos <= low+2 {
		return low
	}
	return pos - 2
}

// The clearing leaves a safe lane on the east side of the fruit.
const (
	guardRow     = 6 * 8
	guardLeft    = 17 * 8
	guardRight   = 23 * 8
	guardPattern = 155
)

var guardX, guardStep, guardDirection, guardStop, guardPush, guardBurn uint8
var burrowed bool

func guardPatrol(x, y uint8) {
	if burrowed {
		if guardBurn > 0 {
			guardBurn--
		}
		return
	}
	if flash == 24 && y-guardRow+24 <= 48 && uint16(x)-uint16(guardX)+24 <= 48 {
		guardStop = 0
		guardPush = 0
		if fireSelected {
			burrowed = true
			guardBurn = 16
			return
		}
		if !windSelected {
			guardStop = 120
			return
		}
		guardDirection = 1
		if guardX < x {
			guardDirection = 255
		}
		guardPush = gustFrames
	}
	if guardStop > 0 {
		guardStop--
	} else if guardPush > 0 {
		guardX = pushed(guardX, guardDirection, guardLeft, guardRight)
		guardPush--
	} else {
		guardStep++
		if guardStep&1 == 0 {
			if guardX == guardLeft {
				guardDirection = 1
			}
			if guardX == guardRight {
				guardDirection = 255
			}
			guardX = guardX + guardDirection
		}
	}
}

func patrol(x, y uint8) {
	if currentRoom == forestRoom {
		guardPatrol(x, y)
	}
	if flash == 24 && windSelected {
		pushMoth(x, y)
	}
	// Widen horizontal spell distance so the far edge cannot wrap to column zero.
	// One cast targets one moth. On the east side, prefer the tablet
	// guard if both are in range.
	hit := flash == 24 && !windSelected && !fireSelected && y-mothY+24 <= 48 && uint16(x)-uint16(mothX)+24 <= 48
	if hit {
		stunned = 120
	} else if stunned > 0 {
		stunned--
	} else {
		flight++
		if pushX > 0 {
			mothX = pushed(mothX, velocity, leftEdge, rightEdge)
			pushX--
			if mothX == leftEdge || mothX == rightEdge {
				pushX = 0
			}
		} else if flight&1 == 0 {
			if mothX == leftEdge {
				velocity = 1
			}
			if mothX == rightEdge {
				velocity = 255 // Move left by one pixel with uint8 wraparound.
			}
			mothX = mothX + velocity
		}
	}
	if currentRoom != dungeonRoom {
		return
	}
	if flash == 24 && !windSelected && !fireSelected && !hit && x-16*8+24 <= 48 && y-bridgeY+24 <= 48 {
		bridgeStun = 120
	} else if bridgeStun > 0 {
		bridgeStun--
	} else {
		bridgeFlight++
		if pushY > 0 {
			bridgeY = pushed(bridgeY, bridgeVelocity, 8*8, 19*8)
			pushY--
			if bridgeY == 8*8 || bridgeY == 19*8 {
				pushY = 0
			}
		} else if bridgeFlight&1 == 0 {
			if bridgeY == 8*8 {
				bridgeVelocity = 1
			}
			if bridgeY == 19*8 {
				bridgeVelocity = 255
			}
			bridgeY = bridgeY + bridgeVelocity
		}
	}
}

func wing(frame, timer uint8) uint8 {
	// Alternate with the flying pose during the last half second.
	if timer > 32 || timer&4 != 0 {
		return 200
	}
	if frame&8 != 0 {
		return 199
	}
	return 198
}

func drawHealth() {
	for i := uint8(1); i <= 3; i++ {
		pattern := uint16(emptyHeart)
		if i <= hearts {
			pattern = fullHeart
		}
		// The lower halves follow the two upper halves and the thorn tile.
		sms.SetBackgroundTile(0, i, pattern)
		// Gold diamonds in the lower trim count remaining lives.
		if i <= lives {
			pattern = pattern + 21
		} else {
			pattern = pattern + 3
		}
		sms.SetBackgroundTile(1, i, pattern)
	}
	if currentRoom == forestRoom && fruitTaken {
		sms.SetBackgroundTile(fruitRow, fruitColumn, 0)
	}
	healthChanged = false
}

// YOU LOSE    Z TO RESTART
var loss = [24]uint8{25, 15, 21, 0, 12, 15, 19, 5, 0, 0, 0, 0, 26, 0, 20, 15, 0, 18, 5, 19, 20, 1, 18, 20}

func gameOver() {
	sms.WaitVBlank()
	sms.SetSpriteCount(0)
	drawHealth()
	for i := uint8(0); i < 24; i++ {
		sms.WaitVBlank()
		sms.StepAudio()
		sms.SetBackgroundTile(12, 4+i, glyphBase+uint16(loss[i]))
	}
	down := sms.Button1Pressed()
	for {
		sms.WaitVBlank()
		sms.StepAudio()
		pressed := sms.Button1Pressed()
		if pressed && !down {
			sms.Restart()
		}
		down = pressed
	}
}

// A hit starts a new protection interval. Return true on defeat.
func takeDamage() bool {
	sms.PlayCue(Hurt)
	healthChanged = true
	grace = 120 // About two seconds at the NTSC frame rate.
	hearts--
	if hearts != 0 {
		return false
	}
	lives--
	if lives == 0 {
		gameOver()
	}
	hearts = 3
	return true
}

func walk(position uint16) {
	x := pixels(uint8(position) & (columns - 1))
	var row uint8
	for offset := position; offset >= columns; offset = offset - columns {
		row++
	}
	y := pixels(row)
	var facing uint8
	var remaining uint8
	var pose uint8
	var leftFoot bool
	var up bool
	var down bool
	var left bool
	var right bool
	var arriving bool
	var arrivalKey uint8
	var transfer bool
	var show bool
	var sceneryDue bool
	// Replace the map preview with grass and draw the page independently.
	sms.WaitVBlank()
	sms.SetBackgroundTile(pageRow, pageColumn, 0)
	sms.HideSprite(4)
	sms.StartMusic(VillageTheme)
	var phase uint8
	var ambientFrame uint8
	for {
		frame := facing + facing + facing + pose
		// Hold each extreme a little longer over a 64-frame cycle.
		lift := uint8(1)
		if phase >= 12 && phase < 52 {
			lift = 2
		}
		if phase >= 22 && phase < 42 {
			lift = 3
		}
		phase = (phase + 1) & 63
		if phase&7 == 0 {
			ambientFrame = (ambientFrame + 1) & 3
		}
		cape := capeFrames[ambientFrame]
		capeX := uint8(0)
		if facing == west {
			capeX = x + 4
			cape = cape + 3
		} else if x >= 4 {
			capeX = x - 4
		}
		patrolled := currentRoom == forestRoom || currentRoom == dungeonRoom
		// Share the next video update with the HUD. Defer an ambient
		// refresh while dialogue, a reveal or a page turn needs the name table.
		if show || phase&7 == 0 {
			sceneryDue = true
		}
		refresh := sceneryDue
		if currentRoom == chamberRoom && (show || spellDue || fleeing != 0 || opening != 0 || phase == 16 || phase == 28 ||
			possession == 32 || possession == 48 || flash > 0 ||
			!rescued && !talking && (beat >= rain-1 && beat < appear || beat >= lash-1 && beat < rest)) ||
			healthChanged || flash == 16 || talking && cursor < lineWidth || hasWind && (show || turning == turnFrames-1) {
			refresh = false
		}
		sms.WaitVBlank()
		// Preserve the crossing key even when the destination faces a different way.
		if transfer {
			sms.HideSprite(4)
			sms.StepAudio()
			arrivalKey = facing
			arriving = true
			if currentRoom == dungeonRoom {
				// Claim all four channels while the outdoor theme keeps time.
				if arrivalKey == north {
					facing = east
					sms.StartAmbience(Ruins)
				}
				sms.StageTilemap(DungeonMap)
				if stonesOpen {
					revealStones()
				}
				if passageOpen {
					revealPassage()
				} else if readTablet {
					sms.SetBackgroundTile(2, 7, 203)
				}
				if readTablet && !hasWind {
					sms.SetBackgroundTile(windRow, windColumn, pagePattern)
				}
				leftEdge = 18 * 8
				rightEdge = 29 * 8
				mothY = 12 * 8
				bridgeY = 8 * 8
				bridgeFlight = 0
				bridgeStun = 0
			} else if currentRoom == cityRoom {
				sms.StartAmbience(WinterCity)
				sms.StageTilemap(CityMap)
				sms.UploadTile(ringerSlot, VillageTiles, 319)
				if burning {
					sms.SetBackgroundTile(13, 4, firePattern)
				} else if !hasFire {
					// Wind occupies the original page slot. Borrow a torch source slot, not its live frame.
					sms.UploadTile(176, VillageTiles, pagePattern)
					sms.SetBackgroundTile(13, 4, 176)
				}
			} else if currentRoom == chamberRoom {
				sms.HideSprite(2)
				if arrivalKey == south {
					sms.StartAmbience(Ruins)
				}
				if curtainOpen {
					sms.StageTilemap(MuralMap)
					// The four corners of the heart bar also use scenery.
					sms.RestoreMapTile(0, 0, ChamberMap)
					sms.RestoreMapTile(0, 4, ChamberMap)
					sms.RestoreMapTile(1, 0, ChamberMap)
					sms.RestoreMapTile(1, 4, ChamberMap)
				} else {
					sms.StageTilemap(ChamberMap)
				}
			} else if currentRoom == forestRoom {
				if facing == west {
					sms.StopAmbience()
					facing = south
				}
				sms.StageTilemap(Woods)
				sms.UploadTile(guardPattern, VillageTiles, guardPattern)
				guardX = guardLeft
				guardStep = 0
				guardStop = 0
				guardPush = 0
				guardBurn = 0
				burrowed = false
				leftEdge = 16 * 8
				rightEdge = 31 * 8
				mothY = 8 * 8
				if trailOpen {
					revealTrail()
				}
			} else {
				sms.StageTilemap(Village)
				if uncovered {
					sms.SetBackgroundTile(12, 24, 158)
				}
				if decision == publicList {
					drawReader()
				}
				sms.SetBackgroundTile(pageRow, pageColumn, 0)
			}
			mothX = leftEdge
			flight = 0
			stunned = 0
			pushX = 0
			pushY = 0
			drawHealth()
			transfer = false
			show = true
			if flash > 0 {
				advanceCast()
			}
			turning = 0
			held = sms.Button1Pressed()
			castHeld = sms.Button2Pressed()
			continue
		}
		busy := healthChanged || spellDue
		if healthChanged {
			if currentRoom == chamberRoom && hearts < 3 {
				// During rain only the lost heart needs repainting.
				sms.SetBackgroundTile(0, hearts+1, emptyHeart)
				sms.SetBackgroundTile(1, hearts+1, emptyHeart+21)
				healthChanged = false
			} else {
				drawHealth()
			}
		}
		// Commit the artwork and collision together as the star blooms.
		if flash == 16 {
			if pendingReveal == revealDoor {
				revealPassage()
				passageOpen = true
			} else if pendingReveal == revealBridge {
				revealStones()
				stonesOpen = true
			} else if pendingReveal == revealRoots {
				revealTrail()
				trailOpen = true
			}
			pendingReveal = 0
		}
		if y >= 8 {
			sms.SetSprite(0, x, y-8, heads[frame])
		} else {
			sms.HideSprite(0)
		}
		sms.SetSprite(1, x, y, bodies[frame])
		if patrolled {
			sms.SetSprite(2, mothX, mothY, wing(flight, stunned))
			if currentRoom == dungeonRoom {
				sms.SetSprite(4, 16*8, bridgeY, wing(bridgeFlight, bridgeStun))
			} else if guardBurn > 0 {
				sms.SetSprite(4, guardX, guardRow, firePattern)
			} else if burrowed {
				sms.HideSprite(4)
			} else if guardStop > 32 || guardStop&4 != 0 {
				sms.SetSprite(4, guardX, guardRow, spark)
			} else {
				sms.SetSprite(4, guardX, guardRow, guardPattern)
			}
		} else if currentRoom == cityRoom && tolls != 0 {
			if ringing || show {
				drawReply()
			}
		} else if hasLight {
			sms.HideSprite(2)
		} else {
			sms.SetSprite(2, pageColumn*8, pageRow*8-lift, pagePattern)
		}

		if currentRoom == chamberRoom && beat >= lash-1 && beat < vanish {
			// Five sprite columns at full reach. Leave three for the traveler and spell.
			sms.HideSprite(3)
		} else {
			sms.SetSprite(3, capeX, y, cape)
		}
		if currentRoom != villageRoom && grace&blinkBit != 0 {
			sms.HideSprite(0)
			sms.HideSprite(1)
			sms.HideSprite(3)
		}
		drawCast(x, y)
		if currentRoom == chamberRoom {
			if spellDue {
				drawSpell()
				spellDue = false
			}
			chamberScene(show, x)
			if opening != 0 {
				drawCurtain()
			} else if !curtainOpen && phase == 16 && !busy {
				sms.UploadTile(hem, VillageTiles, hem-3)
			} else if !curtainOpen && phase == 28 && !busy {
				sms.UploadTile(hem, VillageTiles, hem)
			}
		}
		if learningWind {
			// Split the pattern and name writes across two dialogue frames.
			// Both pages are gone, freeing slot 82 in sprite-addressable VRAM.
			if cursor == 2 {
				sms.UploadTile(pagePattern, VillageTiles, windPattern)
			} else {
				restoreSpell()
				learningWind = false
			}
		}
		// Start the inscription as the star blooms. Retain arch palette and priority.
		if revealed && flash < 16 && litLetters < 5 {
			sms.UploadTile(gatePattern+litLetters, VillageTiles, letters+litLetters)
			litLetters++
		}
		if refresh && (held || !sms.Button1Pressed()) {
			sceneryDue = false
			if currentRoom == villageRoom {
				pattern := fountainFrames[ambientFrame]
				sms.SetBackgroundTile(14, 15, pattern)
				sms.SetBackgroundTile(14, 16, pattern+1)
			} else if currentRoom != cityRoom {
				animateTorches(ambientFrame)
			}
		}

		if show {
			if hasWind {
				restoreSpell()
			}
			sms.ShowDisplay()
			show = false
		}
		// Read the D-pad before audio and patrol work can move input
		// sampling across the frame boundary during a cast.
		if !talking {
			up = sms.UpPressed()
			down = sms.DownPressed()
			left = sms.LeftPressed()
			right = sms.RightPressed()
		}
		roomAudio(x, y)
		if dialogue(position, facing, remaining) {
			continue
		}

		if patrolled {
			patrol(x, y)
		}
		if grace > 0 {
			grace--
		}
		if currentRoom == chamberRoom && !rescued {
			if battle(x, y) {
				remaining = 0
				pose = 0
				position = stairs
				x = 120
				y = 160
				facing = north
				arriving = true
				arrivalKey = north
				turning = 0
				flash = 0
				cycles = 0
				hits = 0
				fatigue = 0
				beat = rain - 1
				sms.StartAmbience(Battle)
				continue
			}
			if talking {
				continue
			}
		}
		// Wait for the crossing direction to be released at the landing cell.
		if arriving {
			if arrivalKey == east && right || arrivalKey == west && left || arrivalKey == north && up || arrivalKey == south && down {
				continue
			}
			arriving = false
		}

		// Commit a whole step before accepting another direction. The lower
		// sprite occupies the collision cell. The head can overlap scenery.
		if remaining == 0 {
			pose = 0
			next := position
			if up {
				facing = north
				if currentRoom == forestRoom && position == arch && trailOpen && sms.EnvironmentFlags(DungeonTerrain, landing)&solid == 0 {
					transfer = true
					currentRoom = dungeonRoom
					position = landing
					x = 0
					y = 16 * 8
					continue
				}
				if currentRoom == chamberRoom && curtainOpen && position == cityDoor && sms.EnvironmentFlags(CityTerrain, cityGate)&solid == 0 {
					transfer = true
					currentRoom = cityRoom
					position = cityGate
					x = 15 * 8
					y = 23 * 8
					continue
				}
				if currentRoom == dungeonRoom && position == carving && passageOpen && sms.EnvironmentFlags(ChamberTerrain, stairs)&solid == 0 {
					transfer = true
					currentRoom = chamberRoom
					position = stairs
					x = 15 * 8
					y = 20 * 8
					continue
				}
				if position >= columns {
					next = position - columns
				}
			} else if down {
				facing = south
				if currentRoom == cityRoom && position-(cityGate-1) < 3 && sms.EnvironmentFlags(ChamberTerrain, cityDoor)&solid == 0 {
					transfer = true
					currentRoom = chamberRoom
					position = cityDoor
					x = 28 * 8
					y = 13 * 8
					continue
				}
				if currentRoom == chamberRoom && rescued && position == stairs && sms.EnvironmentFlags(DungeonTerrain, carving)&solid == 0 {
					transfer = true
					currentRoom = dungeonRoom
					position = carving
					x = 7 * 8
					y = 5 * 8
					continue
				}
				if position < (rows-1)*columns {
					next = position + columns
				}
			} else if left {
				facing = west
				if currentRoom == dungeonRoom && position == landing && sms.EnvironmentFlags(Trees, arch)&solid == 0 {
					transfer = true
					currentRoom = forestRoom
					position = arch
					x = 28 * 8
					y = 14 * 8
					continue
				}
				if currentRoom == forestRoom && x == 0 && onForestRoad(y) && sms.EnvironmentFlags(Terrain, position+(columns-1))&solid == 0 {
					transfer = true
					currentRoom = villageRoom
					position = position + (columns - 1)
					x = (columns - 1) * 8
					continue
				}
				if x > 0 {
					next--
				}
			} else if right {
				facing = east
				if currentRoom == villageRoom && x == (columns-1)*8 && onForestRoad(y) && sms.EnvironmentFlags(Trees, position-(columns-1))&solid == 0 {
					transfer = true
					currentRoom = forestRoom
					position = position - (columns - 1)
					x = 0
					continue
				}
				if x < (columns-1)*8 {
					next++
				}
			}
			if next != position && passable(next) {
				position = next
				remaining = 8
				leftFoot = !leftFoot
			}
		}
		if remaining > 0 {
			if facing == north {
				y--
			} else if facing == south {
				y++
			} else if facing == west {
				x--
			} else {
				x++
			}
			remaining--
			if remaining == 0 && currentRoom == forestRoom && position == fruitRow*columns+fruitColumn && !fruitTaken && hearts < 3 {
				fruitTaken = true
				hearts++
				healthChanged = true
				sms.PlayCue(Heal)
			}
			if remaining == 6 {
				pose = 1
				if leftFoot {
					pose = 2
				}
			} else if remaining == 1 {
				pose = 0
			}
		}
		// Only sample the destination terrain at rest. Check the moving
		// moth against the traveler's feet on every update.
		if patrolled && grace == 0 &&
			(currentRoom == forestRoom && remaining == 0 && sms.EnvironmentFlags(Trees, position)&hazard != 0 ||
				currentRoom == forestRoom && !burrowed && guardStop == 0 && y-guardRow+6 <= 12 && x+6 >= guardX && x <= guardX+6 ||
				stunned == 0 && y-mothY+6 <= 12 && x+6 >= mothX && x <= mothX+6 ||
				currentRoom == dungeonRoom && bridgeStun == 0 && x-16*8+6 <= 12 && y-bridgeY+6 <= 12) && takeDamage() {
			// Both rooms have a safe western landing.
			remaining = 0
			pose = 0
			position = trailRow * columns
			x = 0
			y = trailRow * 8
			arriving = true
			arrivalKey = facing
			facing = east
			flash = 0
			pushX = 0
			pushY = 0
			turning = 0
			pendingReveal = 0
		}
	}
}

func uploadPatterns(slot, first, count uint16) {
	for i := uint16(0); i < count; i++ {
		sms.UploadTile(slot+i, VillageTiles, first+i)
	}
}

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(VillageColors)
	sms.UploadSpritePalette(TravelerColors)
	uploadPatterns(0, 0, sms.TileCount(VillageTiles))
	// The bellringer's four colors have the same indices in both palettes.
	sms.UploadTile(ringerSlot+1, VillageTiles, 320)
	uploadPatterns(ladySlot, ladySheet, 4)
	uploadPatterns(shade, ladySheet+4, 19)
	uploadPatterns(orb, 386, 13)
	sms.StageTilemap(Village)
	drawHealth()
	sms.ShowDisplay()
	if !loadTraveler() {
		return
	}
	for entry := uint16(0); entry < sms.EntityCount(Objects); entry++ {
		if sms.EntityType(Objects, entry) == spawn {
			walk(sms.EntityPosition(Objects, entry))
		}
	}
}
