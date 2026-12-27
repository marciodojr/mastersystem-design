//go:build smsrom

package main

// Each offset identifies a caption in the length-prefixed table.
// Center the text when drawing it so padding takes no cartridge RAM.
const (
	title      = 0
	escape     = 23
	arrival    = 46
	birth      = 68
	born       = 88
	later      = 108
	grandpa    = 123
	caged      = 147
	help       = 174
	tapJump    = 198
	jumpAgain  = 215
	lost       = 243
	restart    = 253
	life       = 277
	ending     = 298
	family     = 316
	dogHen     = 340
	win        = 362
	keeper     = 383
	keeperLine = 399
	boots      = 424
	doubleJump = 446
	wind       = 472
	windLine   = 487
	rope       = 515
	feed       = 531
	fed        = 556
	lower      = 575
	sorter     = 597
	sorterLine = 616
	dogReply   = 637
	cloak      = 660
	hide       = 682
	takeCloak  = 706
	climbHint  = 725
	home       = 754
	uncle      = 779
	warehouse  = 807
	dock       = 832
	allSafe    = 854
	henReply   = 874
	fightHint  = 897
	windHint   = 926
	sortHint   = 955
	takeCat    = 984
	firstHint  = 1002
	secondHint = 1031
	yardHint   = 1060
	farmHint   = 1086
	treeHint   = 1115
	henHint    = 1142
	dockHint   = 1170
	roofHint   = 1197
	beamHint   = 1221
	dogGoal    = 1249
	henGoal    = 1274
	catGoal    = 1299
	finalGoal  = 1315
	takeBoots  = 1341
	catReply   = 1367
	takeRope   = 1396
	gramma     = 1414
	aunt       = 1439
	dotLine    = 1462
	findPills  = 1475
	pillHint   = 1491
	escortHint = 1516
	clinicHint = 1536
	tickName   = 1546
	tickLine   = 1557
	dotReply   = 1576
	tickHint   = 1588
	takeTag    = 1617
	tagLine    = 1633
	callDot    = 1651
	dotSafe    = 1667
)

var captions = [1680]uint8{
	// BERNADETE'S ADVENTURES
	22, 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', 39, 'S', ' ', 'A', 'D', 'V', 'E', 'N', 'T', 'U', 'R', 'E', 'S',
	// MOM FLED THE BIG CITY.
	22, 'M', 'O', 'M', ' ', 'F', 'L', 'E', 'D', ' ', 'T', 'H', 'E', ' ', 'B', 'I', 'G', ' ', 'C', 'I', 'T', 'Y', '.',
	// THE BUS STOPPED HERE.
	21, 'T', 'H', 'E', ' ', 'B', 'U', 'S', ' ', 'S', 'T', 'O', 'P', 'P', 'E', 'D', ' ', 'H', 'E', 'R', 'E', '.',
	// IN THIS LITTLE TOWN
	19, 'I', 'N', ' ', 'T', 'H', 'I', 'S', ' ', 'L', 'I', 'T', 'T', 'L', 'E', ' ', 'T', 'O', 'W', 'N',
	// BERNADETE WAS BORN!
	19, 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ' ', 'W', 'A', 'S', ' ', 'B', 'O', 'R', 'N', '!',
	// YEARS LATER...
	14, 'Y', 'E', 'A', 'R', 'S', ' ', 'L', 'A', 'T', 'E', 'R', '.', '.', '.',
	// GRANDPA: A DOG IS HURT!
	23, 'G', 'R', 'A', 'N', 'D', 'P', 'A', ':', ' ', 'A', ' ', 'D', 'O', 'G', ' ', 'I', 'S', ' ', 'H', 'U', 'R', 'T', '!',
	// A MAN LOCKED IT IN A CAGE.
	26, 'A', ' ', 'M', 'A', 'N', ' ', 'L', 'O', 'C', 'K', 'E', 'D', ' ', 'I', 'T', ' ', 'I', 'N', ' ', 'A', ' ', 'C', 'A', 'G', 'E', '.',
	// CAN YOU FETCH BANDAGES?
	23, 'C', 'A', 'N', ' ', 'Y', 'O', 'U', ' ', 'F', 'E', 'T', 'C', 'H', ' ', 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'S', '?',
	// PRESS 1 TO JUMP.
	16, 'P', 'R', 'E', 'S', 'S', ' ', '1', ' ', 'T', 'O', ' ', 'J', 'U', 'M', 'P', '.',
	// PRESS AGAIN TO DOUBLE JUMP!
	27, 'P', 'R', 'E', 'S', 'S', ' ', 'A', 'G', 'A', 'I', 'N', ' ', 'T', 'O', ' ', 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', '!',
	// GAME OVER
	9, 'G', 'A', 'M', 'E', ' ', 'O', 'V', 'E', 'R',
	// PRESS 1 OR 2 TO RESTART
	23, 'P', 'R', 'E', 'S', 'S', ' ', '1', ' ', 'O', 'R', ' ', '2', ' ', 'T', 'O', ' ', 'R', 'E', 'S', 'T', 'A', 'R', 'T',
	// 1000 POINTS  +1 LIFE
	20, '1', '0', '0', '0', ' ', 'P', 'O', 'I', 'N', 'T', 'S', ' ', ' ', '+', '1', ' ', 'L', 'I', 'F', 'E',
	// EVERYONE IS HOME!
	17, 'E', 'V', 'E', 'R', 'Y', 'O', 'N', 'E', ' ', 'I', 'S', ' ', 'H', 'O', 'M', 'E', '!',
	// TWO CATS IN THE WINDOW.
	23, 'T', 'W', 'O', ' ', 'C', 'A', 'T', 'S', ' ', 'I', 'N', ' ', 'T', 'H', 'E', ' ', 'W', 'I', 'N', 'D', 'O', 'W', '.',
	// TWO BARKS. ONE CLUCK.
	21, 'T', 'W', 'O', ' ', 'B', 'A', 'R', 'K', 'S', '.', ' ', 'O', 'N', 'E', ' ', 'C', 'L', 'U', 'C', 'K', '.',
	// THANK YOU BERNADETE!
	20, 'T', 'H', 'A', 'N', 'K', ' ', 'Y', 'O', 'U', ' ', 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', '!',
	// THE CAGE KEEPER
	15, 'T', 'H', 'E', ' ', 'C', 'A', 'G', 'E', ' ', 'K', 'E', 'E', 'P', 'E', 'R',
	// KEEPER: YOU CANNOT PASS!
	24, 'K', 'E', 'E', 'P', 'E', 'R', ':', ' ', 'Y', 'O', 'U', ' ', 'C', 'A', 'N', 'N', 'O', 'T', ' ', 'P', 'A', 'S', 'S', '!',
	// YOU WON SPRING BOOTS!
	21, 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'S', 'P', 'R', 'I', 'N', 'G', ' ', 'B', 'O', 'O', 'T', 'S', '!',
	// DOUBLE JUMP! 2 OPENS CAGE
	25, 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', '!', ' ', '2', ' ', 'O', 'P', 'E', 'N', 'S', ' ', 'C', 'A', 'G', 'E',
	// THE NORTH WIND
	14, 'T', 'H', 'E', ' ', 'N', 'O', 'R', 'T', 'H', ' ', 'W', 'I', 'N', 'D',
	// WIND: I WILL BLOW YOU AWAY!
	27, 'W', 'I', 'N', 'D', ':', ' ', 'I', ' ', 'W', 'I', 'L', 'L', ' ', 'B', 'L', 'O', 'W', ' ', 'Y', 'O', 'U', ' ', 'A', 'W', 'A', 'Y', '!',
	// YOU WON A ROPE!
	15, 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'A', ' ', 'R', 'O', 'P', 'E', '!',
	// 2 FEED HEN. 2 LOWER HER.
	24, '2', ' ', 'F', 'E', 'E', 'D', ' ', 'H', 'E', 'N', '.', ' ', '2', ' ', 'L', 'O', 'W', 'E', 'R', ' ', 'H', 'E', 'R', '.',
	// SHE ATE THE GRAIN!
	18, 'S', 'H', 'E', ' ', 'A', 'T', 'E', ' ', 'T', 'H', 'E', ' ', 'G', 'R', 'A', 'I', 'N', '!',
	// 2  LOWER HER TO UNCLE
	21, '2', ' ', ' ', 'L', 'O', 'W', 'E', 'R', ' ', 'H', 'E', 'R', ' ', 'T', 'O', ' ', 'U', 'N', 'C', 'L', 'E',
	// THE RUNAWAY SORTER
	18, 'T', 'H', 'E', ' ', 'R', 'U', 'N', 'A', 'W', 'A', 'Y', ' ', 'S', 'O', 'R', 'T', 'E', 'R',
	// SORTER: STAND CLEAR!
	20, 'S', 'O', 'R', 'T', 'E', 'R', ':', ' ', 'S', 'T', 'A', 'N', 'D', ' ', 'C', 'L', 'E', 'A', 'R', '!',
	// BERNADETE: LET HIM GO!
	22, 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ':', ' ', 'L', 'E', 'T', ' ', 'H', 'I', 'M', ' ', 'G', 'O', '!',
	// YOU WON INVISIBILITY!
	21, 'Y', 'O', 'U', ' ', 'W', 'O', 'N', ' ', 'I', 'N', 'V', 'I', 'S', 'I', 'B', 'I', 'L', 'I', 'T', 'Y', '!',
	// 2  HIDE BEFORE THE BEAM
	23, '2', ' ', ' ', 'H', 'I', 'D', 'E', ' ', 'B', 'E', 'F', 'O', 'R', 'E', ' ', 'T', 'H', 'E', ' ', 'B', 'E', 'A', 'M',
	// WALK TO THE CLOAK!
	18, 'W', 'A', 'L', 'K', ' ', 'T', 'O', ' ', 'T', 'H', 'E', ' ', 'C', 'L', 'O', 'A', 'K', '!',
	// CLIMB! 2 RESCUE CAT    00/10
	28, 'C', 'L', 'I', 'M', 'B', '!', ' ', '2', ' ', 'R', 'E', 'S', 'C', 'U', 'E', ' ', 'C', 'A', 'T', ' ', ' ', ' ', ' ', '0', '0', '/', '1', '0',
	// GRANDPA: HE IS SAFE NOW!
	24, 'G', 'R', 'A', 'N', 'D', 'P', 'A', ':', ' ', 'H', 'E', ' ', 'I', 'S', ' ', 'S', 'A', 'F', 'E', ' ', 'N', 'O', 'W', '!',
	// UNCLE: MY HEN IS UP A TREE!
	27, 'U', 'N', 'C', 'L', 'E', ':', ' ', 'M', 'Y', ' ', 'H', 'E', 'N', ' ', 'I', 'S', ' ', 'U', 'P', ' ', 'A', ' ', 'T', 'R', 'E', 'E', '!',
	// TWO CATS WERE LEFT ALONE
	24, 'T', 'W', 'O', ' ', 'C', 'A', 'T', 'S', ' ', 'W', 'E', 'R', 'E', ' ', 'L', 'E', 'F', 'T', ' ', 'A', 'L', 'O', 'N', 'E',
	// INSIDE THE WAREHOUSE.
	21, 'I', 'N', 'S', 'I', 'D', 'E', ' ', 'T', 'H', 'E', ' ', 'W', 'A', 'R', 'E', 'H', 'O', 'U', 'S', 'E', '.',
	// BOTH CATS ARE SAFE!
	19, 'B', 'O', 'T', 'H', ' ', 'C', 'A', 'T', 'S', ' ', 'A', 'R', 'E', ' ', 'S', 'A', 'F', 'E', '!',
	// BERNADETE: I CAN JUMP!
	22, 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ':', ' ', 'I', ' ', 'C', 'A', 'N', ' ', 'J', 'U', 'M', 'P', '!',
	// DODGE! 2 DROP RIGHT  HIT 0/3
	28, 'D', 'O', 'D', 'G', 'E', '!', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', 'R', 'I', 'G', 'H', 'T', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// DODGE LEAVES! 2 DROP HIT 0/3
	28, 'D', 'O', 'D', 'G', 'E', ' ', 'L', 'E', 'A', 'V', 'E', 'S', '!', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// DODGE BOTH. 2 DROP   HIT 0/3
	28, 'D', 'O', 'D', 'G', 'E', ' ', 'B', 'O', 'T', 'H', '.', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// 2  RESCUE THE CAT
	17, '2', ' ', ' ', 'R', 'E', 'S', 'C', 'U', 'E', ' ', 'T', 'H', 'E', ' ', 'C', 'A', 'T',
	// BANDAGES >    1 JUMP  2 TAKE
	28, 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'S', ' ', '>', ' ', ' ', ' ', ' ', '1', ' ', 'J', 'U', 'M', 'P', ' ', ' ', '2', ' ', 'T', 'A', 'K', 'E',
	// CAGE KEY >   JUMP THE SPIKES
	28, 'C', 'A', 'G', 'E', ' ', 'K', 'E', 'Y', ' ', '>', ' ', ' ', ' ', 'J', 'U', 'M', 'P', ' ', 'T', 'H', 'E', ' ', 'S', 'P', 'I', 'K', 'E', 'S',
	// FREE THE DOG WITH GRANDPA
	25, 'F', 'R', 'E', 'E', ' ', 'T', 'H', 'E', ' ', 'D', 'O', 'G', ' ', 'W', 'I', 'T', 'H', ' ', 'G', 'R', 'A', 'N', 'D', 'P', 'A',
	// DOUBLE JUMP FOR GRAIN. 2 GET
	28, 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', ' ', 'F', 'O', 'R', ' ', 'G', 'R', 'A', 'I', 'N', '.', ' ', '2', ' ', 'G', 'E', 'T',
	// DOUBLE JUMP TO EACH BRANCH
	26, 'D', 'O', 'U', 'B', 'L', 'E', ' ', 'J', 'U', 'M', 'P', ' ', 'T', 'O', ' ', 'E', 'A', 'C', 'H', ' ', 'B', 'R', 'A', 'N', 'C', 'H',
	// REACH THE CHICKEN FOR UNCLE
	27, 'R', 'E', 'A', 'C', 'H', ' ', 'T', 'H', 'E', ' ', 'C', 'H', 'I', 'C', 'K', 'E', 'N', ' ', 'F', 'O', 'R', ' ', 'U', 'N', 'C', 'L', 'E',
	// 2 AT HOOK > 2 CLIMB STAIRS
	26, '2', ' ', 'A', 'T', ' ', 'H', 'O', 'O', 'K', ' ', '>', ' ', '2', ' ', 'C', 'L', 'I', 'M', 'B', ' ', 'S', 'T', 'A', 'I', 'R', 'S',
	// JUMP THE GAPS > CHIMNEY
	23, 'J', 'U', 'M', 'P', ' ', 'T', 'H', 'E', ' ', 'G', 'A', 'P', 'S', ' ', '>', ' ', 'C', 'H', 'I', 'M', 'N', 'E', 'Y',
	// LAST CAT BEHIND THE SORTER!
	27, 'L', 'A', 'S', 'T', ' ', 'C', 'A', 'T', ' ', 'B', 'E', 'H', 'I', 'N', 'D', ' ', 'T', 'H', 'E', ' ', 'S', 'O', 'R', 'T', 'E', 'R', '!',
	// CAGE OPEN. PAW BANDAGED!
	24, 'C', 'A', 'G', 'E', ' ', 'O', 'P', 'E', 'N', '.', ' ', 'P', 'A', 'W', ' ', 'B', 'A', 'N', 'D', 'A', 'G', 'E', 'D', '!',
	// UNCLE CAUGHT THE BASKET!
	24, 'U', 'N', 'C', 'L', 'E', ' ', 'C', 'A', 'U', 'G', 'H', 'T', ' ', 'T', 'H', 'E', ' ', 'B', 'A', 'S', 'K', 'E', 'T', '!',
	// FIRST CAT SAFE!
	15, 'F', 'I', 'R', 'S', 'T', ' ', 'C', 'A', 'T', ' ', 'S', 'A', 'F', 'E', '!',
	// YOU SAVED THE SECOND CAT!
	25, 'Y', 'O', 'U', ' ', 'S', 'A', 'V', 'E', 'D', ' ', 'T', 'H', 'E', ' ', 'S', 'E', 'C', 'O', 'N', 'D', ' ', 'C', 'A', 'T', '!',
	// WALK TO THE SPRING BOOTS!
	25, 'W', 'A', 'L', 'K', ' ', 'T', 'O', ' ', 'T', 'H', 'E', ' ', 'S', 'P', 'R', 'I', 'N', 'G', ' ', 'B', 'O', 'O', 'T', 'S', '!',
	// BERNADETE: THE CATS NEED ME!
	28, 'B', 'E', 'R', 'N', 'A', 'D', 'E', 'T', 'E', ':', ' ', 'T', 'H', 'E', ' ', 'C', 'A', 'T', 'S', ' ', 'N', 'E', 'E', 'D', ' ', 'M', 'E', '!',
	// WALK TO THE ROPE!
	17, 'W', 'A', 'L', 'K', ' ', 'T', 'O', ' ', 'T', 'H', 'E', ' ', 'R', 'O', 'P', 'E', '!',
	// GRAMMA: CAN YOU HELP ME?
	24, 'G', 'R', 'A', 'M', 'M', 'A', ':', ' ', 'C', 'A', 'N', ' ', 'Y', 'O', 'U', ' ', 'H', 'E', 'L', 'P', ' ', 'M', 'E', '?',
	// AUNT: I FOUND A STRAY!
	22, 'A', 'U', 'N', 'T', ':', ' ', 'I', ' ', 'F', 'O', 'U', 'N', 'D', ' ', 'A', ' ', 'S', 'T', 'R', 'A', 'Y', '!',
	// THIS IS DOT.
	12, 'T', 'H', 'I', 'S', ' ', 'I', 'S', ' ', 'D', 'O', 'T', '.',
	// FIND HER PILLS!
	15, 'F', 'I', 'N', 'D', ' ', 'H', 'E', 'R', ' ', 'P', 'I', 'L', 'L', 'S', '!',
	// COLLECT THE PILLS    0/3
	24, 'C', 'O', 'L', 'L', 'E', 'C', 'T', ' ', 'T', 'H', 'E', ' ', 'P', 'I', 'L', 'L', 'S', ' ', ' ', ' ', ' ', '0', '/', '3',
	// DOT TO VET. 2 ENTER
	19, 'D', 'O', 'T', ' ', 'T', 'O', ' ', 'V', 'E', 'T', '.', ' ', '2', ' ', 'E', 'N', 'T', 'E', 'R',
	// HELP DOT!
	9, 'H', 'E', 'L', 'P', ' ', 'D', 'O', 'T', '!',
	// GIANT TICK
	10, 'G', 'I', 'A', 'N', 'T', ' ', 'T', 'I', 'C', 'K',
	// TICK: SHE IS MINE!
	18, 'T', 'I', 'C', 'K', ':', ' ', 'S', 'H', 'E', ' ', 'I', 'S', ' ', 'M', 'I', 'N', 'E', '!',
	// LET DOT GO!
	11, 'L', 'E', 'T', ' ', 'D', 'O', 'T', ' ', 'G', 'O', '!',
	// JUMP! THEN 2 DROP    HIT 0/3
	28, 'J', 'U', 'M', 'P', '!', ' ', 'T', 'H', 'E', 'N', ' ', '2', ' ', 'D', 'R', 'O', 'P', ' ', ' ', ' ', ' ', 'H', 'I', 'T', ' ', '0', '/', '3',
	// GET THE COLLAR!
	15, 'G', 'E', 'T', ' ', 'T', 'H', 'E', ' ', 'C', 'O', 'L', 'L', 'A', 'R', '!',
	// A COLLAR FOR DOT!
	17, 'A', ' ', 'C', 'O', 'L', 'L', 'A', 'R', ' ', 'F', 'O', 'R', ' ', 'D', 'O', 'T', '!',
	// 2 TAKE DOT HOME
	15, '2', ' ', 'T', 'A', 'K', 'E', ' ', 'D', 'O', 'T', ' ', 'H', 'O', 'M', 'E',
	// DOT IS WELL!
	12, 'D', 'O', 'T', ' ', 'I', 'S', ' ', 'W', 'E', 'L', 'L', '!',
}
