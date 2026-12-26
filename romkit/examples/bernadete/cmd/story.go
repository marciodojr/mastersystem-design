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
	jumpAgain  = 280
	lost       = 308
	restart    = 336
	life       = 364
	ending     = 392
	family     = 420
	dogHen     = 448
	win        = 476
	keeper     = 504
	keeperLine = 532
	boots      = 560
	doubleJump = 588
	wind       = 616
	windLine   = 644
	rope       = 672
	feed       = 700
	fed        = 728
	lower      = 756
	sorter     = 784
	sorterLine = 812
	dogReply   = 840
	cloak      = 868
	hide       = 896
	sensed     = 924
	catTwo     = 952
	home       = 980
	uncle      = 1008
	warehouse  = 1036
	dock       = 1064
	allSafe    = 1092
	henReply   = 1120
	fightHint  = 1148
	windHint   = 1176
	sortHint   = 1204
	takeCat    = 1232
	firstHint  = 1260
	secondHint = 1288
	yardHint   = 1316
	farmHint   = 1344
	treeHint   = 1372
	henHint    = 1400
	dockHint   = 1428
	shelfHint  = 1456
	beamHint   = 1484
	dogGoal    = 1512
	henGoal    = 1540
	catGoal    = 1568
	searchGoal = 1596
	finalGoal  = 1624
	takeBoots  = 1652
	catReply   = 1680
	takeRope   = 1708
	gramma     = 1736
)

var captions = [1764]uint8{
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
	// PRESS 1 TO JUMP.
	' ', ' ', ' ', ' ', ' ', ' ', 'P', 'R', 'E', 'S', 'S', ' ', '1', ' ', 'T', 'O', ' ', 'J', 'U', 'M', 'P', '.', ' ', ' ', ' ', ' ', ' ', ' ',
	// PRESS AGAIN TO DOUBLE JUMP!
	'P', 'R', 'E', 'S', 'S', ' ', 'A', 'G', 'A', 'I', 'N', ' ', 'T', 'O', ' ', 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', '!', ' ',
	// GAME OVER
	' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', 'G', 'A', 'M', 'E', ' ', 'O', 'V', 'E', 'R', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// PRESS 1 OR 2 TO RESTART
	' ', ' ', 'P', 'R', 'E', 'S', 'S', ' ', '1', ' ', 'O', 'R', ' ', '2', ' ', 'T', 'O', ' ', 'R', 'E', 'S', 'T', 'A', 'R', 'T', ' ', ' ', ' ',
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
	// KEEPER: YOU CANNOT PASS!
	' ', ' ', 'K', 'E', 'E', 'P', 'E', 'R', ':', ' ', 'Y', 'O', 'U', ' ', 'C', 'A', 'N', 'N', 'O', 'T', ' ', 'P', 'A', 'S', 'S', '!', ' ', ' ',
	// YOU WON SPRING BOOTS!
	' ', ' ', ' ', 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'S', 'P', 'R', 'I', 'N', 'G', ' ', 'B', 'O', 'O', 'T', 'S', '!', ' ', ' ', ' ', ' ',
	// DOUBLE JUMP! 2 OPENS CAGE
	' ', 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', '!', ' ', '2', ' ', 'O', 'P', 'E', 'N', 'S', ' ', 'C', 'A', 'G', 'E', ' ', ' ',
	// THE NORTH WIND
	' ', ' ', ' ', ' ', ' ', ' ', ' ', 'T', 'H', 'E', ' ', 'N', 'O', 'R', 'T', 'H', ' ', 'W', 'I', 'N', 'D', ' ', ' ', ' ', ' ', ' ', ' ', ' ',
	// WIND: I WILL BLOW YOU AWAY!
	'W', 'I', 'N', 'D', ':', ' ', 'I', ' ', 'W', 'I', 'L', 'L', ' ', 'B', 'L', 'O', 'W', ' ', 'Y', 'O', 'U', ' ', 'A', 'W', 'A', 'Y', '!', ' ',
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
	// SORTER: STAND CLEAR!
	' ', ' ', ' ', ' ', 'S', 'O', 'R', 'T', 'E', 'R', ':', ' ', 'S', 'T', 'A', 'N', 'D', ' ', 'C', 'L', 'E', 'A', 'R', '!', ' ', ' ', ' ', ' ',
	// BERNADETE: LET HIM GO!
	' ', ' ', ' ', 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ':', ' ', 'L', 'E', 'T', ' ', 'H', 'I', 'M', ' ', 'G', 'O', '!', ' ', ' ', ' ',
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
	// UNCLE: MY HEN IS UP A TREE!
	'U', 'N', 'C', 'L', 'E', ':', ' ', 'M', 'Y', ' ', 'H', 'E', 'N', ' ', 'I', 'S', ' ', 'U', 'P', ' ', 'A', ' ', 'T', 'R', 'E', 'E', '!', ' ',
	// TWO CATS WERE LEFT ALONE
	' ', ' ', 'T', 'W', 'O', ' ', 'C', 'A', 'T', 'S', ' ', 'W', 'E', 'R', 'E', ' ', 'L', 'E', 'F', 'T', ' ', 'A', 'L', 'O', 'N', 'E', ' ', ' ',
	// INSIDE THE WAREHOUSE.
	' ', ' ', ' ', 'I', 'N', 'S', 'I', 'D', 'E', ' ', 'T', 'H', 'E', ' ', 'W', 'A', 'R', 'E', 'H', 'O', 'U', 'S', 'E', '.', ' ', ' ', ' ', ' ',
	// BOTH CATS ARE SAFE!
	' ', ' ', ' ', ' ', 'B', 'O', 'T', 'H', ' ', 'C', 'A', 'T', 'S', ' ', 'A', 'R', 'E', ' ', 'S', 'A', 'F', 'E', '!', ' ', ' ', ' ', ' ', ' ',
	// BERNADETE: I CAN JUMP!
	' ', ' ', ' ', 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ':', ' ', 'I', ' ', 'C', 'A', 'N', ' ', 'J', 'U', 'M', 'P', '!', ' ', ' ', ' ',
	// DODGE! 2 DROP RIGHT  HIT 0/3
	'D', 'O', 'D', 'G', 'E', '!', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', 'R', 'I', 'G', 'H', 'T', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// DODGE LEAVES! 2 DROP HIT 0/3
	'D', 'O', 'D', 'G', 'E', ' ', 'L', 'E', 'A', 'V', 'E', 'S', '!', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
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
	// DOUBLE JUMP FOR GRAIN. 2 GET
	'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', ' ', 'F', 'O', 'R', ' ', 'G', 'R', 'A', 'I', 'N', '.', ' ', '2', ' ', 'G', 'E', 'T',
	// DOUBLE JUMP TO EACH BRANCH
	' ', 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', ' ', 'T', 'O', ' ', 'E', 'A', 'C', 'H', ' ', 'B', 'R', 'A', 'N', 'C', 'H', ' ',
	// REACH THE CHICKEN FOR UNCLE
	'R', 'E', 'A', 'C', 'H', ' ', 'T', 'H', 'E', ' ', 'C', 'H', 'I', 'C', 'K', 'E', 'N', ' ', 'F', 'O', 'R', ' ', 'U', 'N', 'C', 'L', 'E', ' ',
	// FIRST CAT >  2 AT ROPE HOOK
	'F', 'I', 'R', 'S', 'T', ' ', 'C', 'A', 'T', ' ', '>', ' ', ' ', '2', ' ', 'A', 'T', ' ', 'R', 'O', 'P', 'E', ' ', 'H', 'O', 'O', 'K', ' ',
	// 2 AT HOOK. FOLLOW THE MEOW
	' ', '2', ' ', 'A', 'T', ' ', 'H', 'O', 'O', 'K', '.', ' ', 'F', 'O', 'L', 'L', 'O', 'W', ' ', 'T', 'H', 'E', ' ', 'M', 'E', 'O', 'W', ' ',
	// FIND THE OTHER CAT
	' ', ' ', ' ', ' ', ' ', 'F', 'I', 'N', 'D', ' ', 'T', 'H', 'E', ' ', 'O', 'T', 'H', 'E', 'R', ' ', 'C', 'A', 'T', ' ', ' ', ' ', ' ', ' ',
	// CAGE OPEN. PAW BANDAGED!
	' ', ' ', 'C', 'A', 'G', 'E', ' ', 'O', 'P', 'E', 'N', '.', ' ', 'P', 'A', 'W', ' ', 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'D', '!', ' ', ' ',
	// UNCLE CAUGHT THE BASKET!
	' ', ' ', 'U', 'N', 'C', 'L', 'E', ' ', 'C', 'A', 'U', 'G', 'H', 'T', ' ', 'T', 'H', 'E', ' ', 'B', 'A', 'S', 'K', 'E', 'T', '!', ' ', ' ',
	// ONE CAT SAFE ON THE DOCK!
	' ', 'O', 'N', 'E', ' ', 'C', 'A', 'T', ' ', 'S', 'A', 'F', 'E', ' ', 'O', 'N', ' ', 'T', 'H', 'E', ' ', 'D', 'O', 'C', 'K', '!', ' ', ' ',
	// A CAT BEHIND THE SORTER!
	' ', ' ', 'A', ' ', 'C', 'A', 'T', ' ', 'B', 'E', 'H', 'I', 'N', 'D', ' ', 'T', 'H', 'E', ' ', 'S', 'O', 'R', 'T', 'E', 'R', '!', ' ', ' ',
	// YOU SAVED THE SECOND CAT!
	' ', 'Y', 'O', 'U', ' ', 'S', 'A', 'V', 'E', 'D', ' ', 'T', 'H', 'E', ' ', 'S', 'E', 'C', 'O', 'N', 'D', ' ', 'C', 'A', 'T', '!', ' ', ' ',
	// WALK TO THE SPRING BOOTS!
	' ', 'W', 'A', 'L', 'K', ' ', 'T', 'O', ' ', 'T', 'H', 'E', ' ', 'S', 'P', 'R', 'I', 'N', 'G', ' ', 'B', 'O', 'O', 'T', 'S', '!', ' ', ' ',
	// BERNADETE: THE CATS NEED ME!
	'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ':', ' ', 'T', 'H', 'E', ' ', 'C', 'A', 'T', 'S', ' ', 'N', 'E', 'E', 'D', ' ', 'M', 'E', '!',
	// WALK TO THE ROPE!
	' ', ' ', ' ', ' ', ' ', 'W', 'A', 'L', 'K', ' ', 'T', 'O', ' ', 'T', 'H', 'E', ' ', 'R', 'O', 'P', 'E', '!', ' ', ' ', ' ', ' ', ' ', ' ',
	// GRAMMA: CAN YOU HELP ME?
	' ', ' ', 'G', 'R', 'A', 'M', 'M', 'A', ':', ' ', 'C', 'A', 'N', ' ', 'Y', 'O', 'U', ' ', 'H', 'E', 'L', 'P', ' ', 'M', 'E', '?', ' ', ' ',
}
