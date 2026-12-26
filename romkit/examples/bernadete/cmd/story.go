//go:build smsrom

package main

// The ROM subset has no strings. Each caption is a centered 28-cell
// row of character codes. Its offset also identifies the row in the HUD.
const (
	title      = 0
	escape     = 28
	arrival    = 56
	birth      = 84
	born       = 112
	later      = 140
	grandpa    = 168
	caged      = 196
	help       = 224
	tapJump    = 252
	holdJump   = 280
	lost       = 308
	retry      = 336
	safe       = 364
	controls   = 392
	life       = 420
	ending     = 448
	family     = 476
	dogHen     = 504
	win        = 532
	keeper     = 560
	leap       = 588
	boots      = 616
	jumpHigh   = 644
	wind       = 672
	shelter    = 700
	rope       = 728
	feed       = 756
	fed        = 784
	lower      = 812
	sorter     = 840
	crates     = 868
	counter    = 896
	cloak      = 924
	hide       = 952
	sensed     = 980
	catTwo     = 1008
	home       = 1036
	uncle      = 1064
	warehouse  = 1092
	dock       = 1120
	allSafe    = 1148
	switchHint = 1176
	fightHint  = 1204
	windHint   = 1232
	sortHint   = 1260
	takeCat    = 1288
	firstHint  = 1316
	secondHint = 1344
	yardHint   = 1372
	farmHint   = 1400
	treeHint   = 1428
	henHint    = 1456
	dockHint   = 1484
	shelfHint  = 1512
	beamHint   = 1540
	firstGoal  = 1568
	secondGoal = 1596
	dogGoal    = 1624
	grainGoal  = 1652
	forkGoal   = 1680
	henGoal    = 1708
	catGoal    = 1736
	searchGoal = 1764
	finalGoal  = 1792
)

var captions = [1820]uint8{
	// BERNADETE'S ADVENTURES
	' ', ' ', ' ', 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', 39, 'S', ' ', 'A', 'D', 'V', 'E', 'N', 'T', 'U', 'R', 'E', 'S', ' ', ' ', ' ',
	// MOM FLED THE BIG CITY.
	' ', ' ', ' ', 'M', 'O', 'M', ' ', 'F', 'L', 'E', 'D', ' ', 'T', 'H', 'E', ' ', 'B', 'I', 'G', ' ', 'C', 'I', 'T', 'Y', '.', ' ', ' ', ' ',
	// THE BUS STOPPED HERE.
	' ', ' ', ' ', 'T', 'H', 'E', ' ', 'B', 'U', 'S', ' ', 'S', 'T', 'O', 'P', 'P', 'E', 'D', ' ', 'H', 'E', 'R', 'E', '.', ' ', ' ', ' ', ' ',
	// IN THIS LITTLE TOWN
	' ', ' ', ' ', ' ', 'I', 'N', ' ', 'T', 'H', 'I', 'S', ' ', 'L', 'I', 'T', 'T', 'L', 'E', ' ', 'T', 'O', 'W', 'N', ' ', ' ', ' ', ' ', ' ',
	// BERNADETE WAS BORN!
	' ', ' ', ' ', ' ', 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ' ', 'W', 'A', 'S', ' ', 'B', 'O', 'R', 'N', '!', ' ', ' ', ' ', ' ', ' ',
	// YEARS LATER...
	' ', ' ', ' ', ' ', ' ', ' ', ' ', 'Y', 'E', 'A', 'R', 'S', ' ', 'L', 'A', 'T', 'E', 'R', '.', '.', '.', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// GRANDPA: A DOG IS HURT!
	' ', ' ', 'G', 'R', 'A', 'N', 'D', 'P', 'A', ':', ' ', 'A', ' ', 'D', 'O', 'G', ' ', 'I', 'S', ' ', 'H', 'U', 'R', 'T', '!', ' ', ' ', ' ',
	// A MAN LOCKED IT IN A CAGE.
	' ', 'A', ' ', 'M', 'A', 'N', ' ', 'L', 'O', 'C', 'K', 'E', 'D', ' ', 'I', 'T', ' ', 'I', 'N', ' ', 'A', ' ', 'C', 'A', 'G', 'E', '.', ' ',
	// CAN YOU FETCH BANDAGES?
	' ', ' ', 'C', 'A', 'N', ' ', 'Y', 'O', 'U', ' ', 'F', 'E', 'T', 'C', 'H', ' ', 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'S', '?', ' ', ' ', ' ',
	// TAP 1 FOR A NORMAL JUMP.
	' ', ' ', 'T', 'A', 'P', ' ', '1', ' ', 'F', 'O', 'R', ' ', 'A', ' ', 'N', 'O', 'R', 'M', 'A', 'L', ' ', 'J', 'U', 'M', 'P', '.', ' ', ' ',
	// HOLD 1 FOR 0.4S TO JUMP HIGH
	'H', 'O', 'L', 'D', ' ', '1', ' ', 'F', 'O', 'R', ' ', '0', '.', '4', 'S', ' ', 'T', 'O', ' ', 'J', 'U', 'M', 'P', ' ', 'H', 'I', 'G', 'H',
	// GAME OVER
	' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', 'G', 'A', 'M', 'E', ' ', 'O', 'V', 'E', 'R', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// TRY AGAIN!
	' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', 'T', 'R', 'Y', ' ', 'A', 'G', 'A', 'I', 'N', '!', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// BACK TO THE PHASE START.
	' ', ' ', 'B', 'A', 'C', 'K', ' ', 'T', 'O', ' ', 'T', 'H', 'E', ' ', 'P', 'H', 'A', 'S', 'E', ' ', 'S', 'T', 'A', 'R', 'T', '.', ' ', ' ',
	// 1 JUMP   2 HELP AT THE GOAL
	'1', ' ', 'J', 'U', 'M', 'P', ' ', ' ', ' ', '2', ' ', 'H', 'E', 'L', 'P', ' ', 'A', 'T', ' ', 'T', 'H', 'E', ' ', 'G', 'O', 'A', 'L', ' ',
	// 1000 POINTS  +1 LIFE
	' ', ' ', ' ', ' ', '1', '0', '0', '0', ' ', 'P', 'O', 'I', 'N', 'T', 'S', ' ', ' ', '+', '1', ' ', 'L', 'I', 'F', 'E', ' ', ' ', ' ', ' ',
	// EVERYONE IS HOME!
	' ', ' ', ' ', ' ', ' ', 'E', 'V', 'E', 'R', 'Y', 'O', 'N', 'E', ' ', 'I', 'S', ' ', 'H', 'O', 'M', 'E', '!', ' ', ' ', ' ', ' ', ' ', ' ',
	// TWO CATS IN THE WINDOW.
	' ', ' ', 'T', 'W', 'O', ' ', 'C', 'A', 'T', 'S', ' ', 'I', 'N', ' ', 'T', 'H', 'E', ' ', 'W', 'I', 'N', 'D', 'O', 'W', '.', ' ', ' ', ' ',
	// ONE BARK. ONE CLUCK.
	' ', ' ', ' ', ' ', 'O', 'N', 'E', ' ', 'B', 'A', 'R', 'K', '.', ' ', 'O', 'N', 'E', ' ', 'C', 'L', 'U', 'C', 'K', '.', ' ', ' ', ' ', ' ',
	// THANK YOU BERNADETE!
	' ', ' ', ' ', ' ', 'T', 'H', 'A', 'N', 'K', ' ', 'Y', 'O', 'U', ' ', 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', '!', ' ', ' ', ' ', ' ',
	// THE CAGE KEEPER
	' ', ' ', ' ', ' ', ' ', ' ', 'T', 'H', 'E', ' ', 'C', 'A', 'G', 'E', ' ', 'K', 'E', 'E', 'P', 'E', 'R', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// JUMP HIS CHARGE. FOLLOW HIM!
	'J', 'U', 'M', 'P', ' ', 'H', 'I', 'S', ' ', 'C', 'H', 'A', 'R', 'G', 'E', '.', ' ', 'F', 'O', 'L', 'L', 'O', 'W', ' ', 'H', 'I', 'M', '!',
	// YOU WON SPRING BOOTS!
	' ', ' ', ' ', 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'S', 'P', 'R', 'I', 'N', 'G', ' ', 'B', 'O', 'O', 'T', 'S', '!', ' ', ' ', ' ', ' ',
	// HOLD 1 TO LEAP. 2 OPENS CAGE
	'H', 'O', 'L', 'D', ' ', '1', ' ', 'T', 'O', ' ', 'L', 'E', 'A', 'P', '.', ' ', '2', ' ', 'O', 'P', 'E', 'N', 'S', ' ', 'C', 'A', 'G', 'E',
	// THE NORTH WIND
	' ', ' ', ' ', ' ', ' ', ' ', ' ', 'T', 'H', 'E', ' ', 'N', 'O', 'R', 'T', 'H', ' ', 'W', 'I', 'N', 'D', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// RUN LEFT. WAIT FOR THE LULL!
	'R', 'U', 'N', ' ', 'L', 'E', 'F', 'T', '.', ' ', 'W', 'A', 'I', 'T', ' ', 'F', 'O', 'R', ' ', 'T', 'H', 'E', ' ', 'L', 'U', 'L', 'L', '!',
	// YOU WON A ROPE!
	' ', ' ', ' ', ' ', ' ', ' ', 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'A', ' ', 'R', 'O', 'P', 'E', '!', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// 2 FEED HEN. 2 LOWER HER.
	' ', ' ', '2', ' ', 'F', 'E', 'E', 'D', ' ', 'H', 'E', 'N', '.', ' ', '2', ' ', 'L', 'O', 'W', 'E', 'R', ' ', 'H', 'E', 'R', '.', ' ', ' ',
	// SHE ATE THE GRAIN!
	' ', ' ', ' ', ' ', ' ', 'S', 'H', 'E', ' ', 'A', 'T', 'E', ' ', 'T', 'H', 'E', ' ', 'G', 'R', 'A', 'I', 'N', '!', ' ', ' ', ' ', ' ', ' ',
	// 2  LOWER HER TO UNCLE
	' ', ' ', ' ', '2', ' ', ' ', 'L', 'O', 'W', 'E', 'R', ' ', 'H', 'E', 'R', ' ', 'T', 'O', ' ', 'U', 'N', 'C', 'L', 'E', ' ', ' ', ' ', ' ',
	// THE RUNAWAY SORTER
	' ', ' ', ' ', ' ', ' ', 'T', 'H', 'E', ' ', 'R', 'U', 'N', 'A', 'W', 'A', 'Y', ' ', 'S', 'O', 'R', 'T', 'E', 'R', ' ', ' ', ' ', ' ', ' ',
	// JUMP OVER BOTH CRATES!
	' ', ' ', ' ', 'J', 'U', 'M', 'P', ' ', 'O', 'V', 'E', 'R', ' ', 'B', 'O', 'T', 'H', ' ', 'C', 'R', 'A', 'T', 'E', 'S', '!', ' ', ' ', ' ',
	// JUMP ABOVE. PRESS 2 TO DROP!
	'J', 'U', 'M', 'P', ' ', 'A', 'B', 'O', 'V', 'E', '.', ' ', 'P', 'R', 'E', 'S', 'S', ' ', '2', ' ', 'T', 'O', ' ', 'D', 'R', 'O', 'P', '!',
	// YOU WON INVISIBILITY!
	' ', ' ', ' ', 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'I', 'N', 'V', 'I', 'S', 'I', 'B', 'I', 'L', 'I', 'T', 'Y', '!', ' ', ' ', ' ', ' ',
	// 2  HIDE BEFORE THE BEAM
	' ', ' ', '2', ' ', ' ', 'H', 'I', 'D', 'E', ' ', 'B', 'E', 'F', 'O', 'R', 'E', ' ', 'T', 'H', 'E', ' ', 'B', 'E', 'A', 'M', ' ', ' ', ' ',
	// THE SENSOR SPOTTED YOU!
	' ', ' ', 'T', 'H', 'E', ' ', 'S', 'E', 'N', 'S', 'O', 'R', ' ', 'S', 'P', 'O', 'T', 'T', 'E', 'D', ' ', 'Y', 'O', 'U', '!', ' ', ' ', ' ',
	// MEOW! ONE MORE CAT...
	' ', ' ', ' ', 'M', 'E', 'O', 'W', '!', ' ', 'O', 'N', 'E', ' ', 'M', 'O', 'R', 'E', ' ', 'C', 'A', 'T', '.', '.', '.', ' ', ' ', ' ', ' ',
	// GRANDPA: HE IS SAFE NOW!
	' ', ' ', 'G', 'R', 'A', 'N', 'D', 'P', 'A', ':', ' ', 'H', 'E', ' ', 'I', 'S', ' ', 'S', 'A', 'F', 'E', ' ', 'N', 'O', 'W', '!', ' ', ' ',
	// UNCLE: I HEAR A CHICKEN!
	' ', ' ', 'U', 'N', 'C', 'L', 'E', ':', ' ', 'I', ' ', 'H', 'E', 'A', 'R', ' ', 'A', ' ', 'C', 'H', 'I', 'C', 'K', 'E', 'N', '!', ' ', ' ',
	// TWO CATS WERE LEFT ALONE
	' ', ' ', 'T', 'W', 'O', ' ', 'C', 'A', 'T', 'S', ' ', 'W', 'E', 'R', 'E', ' ', 'L', 'E', 'F', 'T', ' ', 'A', 'L', 'O', 'N', 'E', ' ', ' ',
	// INSIDE THE WAREHOUSE.
	' ', ' ', ' ', 'I', 'N', 'S', 'I', 'D', 'E', ' ', 'T', 'H', 'E', ' ', 'W', 'A', 'R', 'E', 'H', 'O', 'U', 'S', 'E', '.', ' ', ' ', ' ', ' ',
	// BOTH CATS ARE SAFE!
	' ', ' ', ' ', ' ', 'B', 'O', 'T', 'H', ' ', 'C', 'A', 'T', 'S', ' ', 'A', 'R', 'E', ' ', 'S', 'A', 'F', 'E', '!', ' ', ' ', ' ', ' ', ' ',
	// JUMP ABOVE SWITCH. 2 TO DROP
	'J', 'U', 'M', 'P', ' ', 'A', 'B', 'O', 'V', 'E', ' ', 'S', 'W', 'I', 'T', 'C', 'H', '.', ' ', '2', ' ', 'T', 'O', ' ', 'D', 'R', 'O', 'P',
	// DODGE! 2 DROP LEFT   HIT 0/3
	'D', 'O', 'D', 'G', 'E', '!', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', 'L', 'E', 'F', 'T', ' ', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// < LEAVES! 2 DROP     HIT 0/3
	'<', ' ', 'L', 'E', 'A', 'V', 'E', 'S', '!', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', ' ', ' ', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// DODGE BOTH. 2 DROP   HIT 0/3
	'D', 'O', 'D', 'G', 'E', ' ', 'B', 'O', 'T', 'H', '.', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// 2  RESCUE THE CAT
	' ', ' ', ' ', ' ', ' ', '2', ' ', ' ', 'R', 'E', 'S', 'C', 'U', 'E', ' ', 'T', 'H', 'E', ' ', 'C', 'A', 'T', ' ', ' ', ' ', ' ', ' ', ' ',
	// BANDAGES >    1 JUMP  2 TAKE
	'B', 'A', 'N', 'D', 'A', 'G', 'E', 'S', ' ', '>', ' ', ' ', ' ', ' ', '1', ' ', 'J', 'U', 'M', 'P', ' ', ' ', '2', ' ', 'T', 'A', 'K', 'E',
	// CAGE KEY >   JUMP THE SPIKES
	'C', 'A', 'G', 'E', ' ', 'K', 'E', 'Y', ' ', '>', ' ', ' ', ' ', 'J', 'U', 'M', 'P', ' ', 'T', 'H', 'E', ' ', 'S', 'P', 'I', 'K', 'E', 'S',
	// FREE THE DOG WITH GRANDPA
	' ', 'F', 'R', 'E', 'E', ' ', 'T', 'H', 'E', ' ', 'D', 'O', 'G', ' ', 'W', 'I', 'T', 'H', ' ', 'G', 'R', 'A', 'N', 'D', 'P', 'A', ' ', ' ',
	// HOLD 1 FOR GRAIN. 2 TAKE
	' ', ' ', 'H', 'O', 'L', 'D', ' ', '1', ' ', 'F', 'O', 'R', ' ', 'G', 'R', 'A', 'I', 'N', '.', ' ', '2', ' ', 'T', 'A', 'K', 'E', ' ', ' ',
	// HOLD 1 FOR EACH BRANCH
	' ', ' ', ' ', 'H', 'O', 'L', 'D', ' ', '1', ' ', 'F', 'O', 'R', ' ', 'E', 'A', 'C', 'H', ' ', 'B', 'R', 'A', 'N', 'C', 'H', ' ', ' ', ' ',
	// REACH THE CHICKEN FOR UNCLE
	'R', 'E', 'A', 'C', 'H', ' ', 'T', 'H', 'E', ' ', 'C', 'H', 'I', 'C', 'K', 'E', 'N', ' ', 'F', 'O', 'R', ' ', 'U', 'N', 'C', 'L', 'E', ' ',
	// FIRST CAT >  2 AT ROPE HOOK
	'F', 'I', 'R', 'S', 'T', ' ', 'C', 'A', 'T', ' ', '>', ' ', ' ', '2', ' ', 'A', 'T', ' ', 'R', 'O', 'P', 'E', ' ', 'H', 'O', 'O', 'K', ' ',
	// 2 AT HOOK. FOLLOW THE MEOW
	' ', '2', ' ', 'A', 'T', ' ', 'H', 'O', 'O', 'K', '.', ' ', 'F', 'O', 'L', 'L', 'O', 'W', ' ', 'T', 'H', 'E', ' ', 'M', 'E', 'O', 'W', ' ',
	// FIND THE OTHER CAT
	' ', ' ', ' ', ' ', ' ', 'F', 'I', 'N', 'D', ' ', 'T', 'H', 'E', ' ', 'O', 'T', 'H', 'E', 'R', ' ', 'C', 'A', 'T', ' ', ' ', ' ', ' ', ' ',
	// BANDAGES FOR THE DOG!
	' ', ' ', ' ', 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'S', ' ', 'F', 'O', 'R', ' ', 'T', 'H', 'E', ' ', 'D', 'O', 'G', '!', ' ', ' ', ' ', ' ',
	// THE CAGE KEY!
	' ', ' ', ' ', ' ', ' ', ' ', ' ', 'T', 'H', 'E', ' ', 'C', 'A', 'G', 'E', ' ', 'K', 'E', 'Y', '!', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// CAGE OPEN. PAW BANDAGED!
	' ', ' ', 'C', 'A', 'G', 'E', ' ', 'O', 'P', 'E', 'N', '.', ' ', 'P', 'A', 'W', ' ', 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'D', '!', ' ', ' ',
	// GRAIN FOR THE CHICKEN!
	' ', ' ', ' ', 'G', 'R', 'A', 'I', 'N', ' ', 'F', 'O', 'R', ' ', 'T', 'H', 'E', ' ', 'C', 'H', 'I', 'C', 'K', 'E', 'N', '!', ' ', ' ', ' ',
	// THERE! IN THE TREE TOP!
	' ', ' ', 'T', 'H', 'E', 'R', 'E', '!', ' ', 'I', 'N', ' ', 'T', 'H', 'E', ' ', 'T', 'R', 'E', 'E', ' ', 'T', 'O', 'P', '!', ' ', ' ', ' ',
	// UNCLE CAUGHT THE BASKET!
	' ', ' ', 'U', 'N', 'C', 'L', 'E', ' ', 'C', 'A', 'U', 'G', 'H', 'T', ' ', 'T', 'H', 'E', ' ', 'B', 'A', 'S', 'K', 'E', 'T', '!', ' ', ' ',
	// ONE CAT SAFE ON THE DOCK!
	' ', 'O', 'N', 'E', ' ', 'C', 'A', 'T', ' ', 'S', 'A', 'F', 'E', ' ', 'O', 'N', ' ', 'T', 'H', 'E', ' ', 'D', 'O', 'C', 'K', '!', ' ', ' ',
	// A CAT BEHIND THE SORTER!
	' ', ' ', 'A', ' ', 'C', 'A', 'T', ' ', 'B', 'E', 'H', 'I', 'N', 'D', ' ', 'T', 'H', 'E', ' ', 'S', 'O', 'R', 'T', 'E', 'R', '!', ' ', ' ',
	// YOU SAVED THE SECOND CAT!
	' ', 'Y', 'O', 'U', ' ', 'S', 'A', 'V', 'E', 'D', ' ', 'T', 'H', 'E', ' ', 'S', 'E', 'C', 'O', 'N', 'D', ' ', 'C', 'A', 'T', '!', ' ', ' ',
}
