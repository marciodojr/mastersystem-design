# 7 · Design a wave in Go

[Tidewatch](README.md) · [Bring the fleet home](06-fleet.md) · [Recover the experiment](#recover-the-experiment)

What happens if you give the first Skitter twice as much of a head start? On the left, four Skitters march in a tight line. On the right, the leader reaches the same plank while the fourth Skitter is still waiting to enter.

![Two runs with the same Bolt at the bend. The right column spreads out, the last Skitter falls later and the player finishes with one fewer coin.](images/07-opening/opening.gif)

*Both players use the same buttons. Watch the road just below the empty pad, then compare the coin counters. The recording skips some of the waiting between shots.*

In this lesson you'll change two numbers in **Visual Studio Code** or any **plain-text editor**. SMS Engine includes the compiler. You can skip the terminal, Go installation and editor extensions.

## Make a copy called Long Pier

1. Open **Practice** after [Lesson 6](06-fleet.md). In **Entities**, select **Skitter**. Look for **Animation · Patter** under **Graphic** and **Lantern Pier (1,14)** under **Used in maps**. Check your pennant in **Tiles → Editor → Fleet** and choose **Save**.
2. Choose **Open folder → Save a project copy**. Type **Long Pier** in **Project name**. Take note of the parent folder. If the name is taken, use a fresh name. Choose **Save a copy**.
3. Look at the bottom left. The original is still open. Choose **Open folder** and select **Long Pier** under **Recent projects**. Check the name again.

![Save Practice 06 as Long Pier, return to Welcome and open Long Pier from Recent projects.](images/07-opening/duplicate.gif)

*This example starts from a recovered Practice 06. A project you've used since Lesson 1 can simply be called Practice.*

4. In VS Code choose **File → Open File**. In another editor use **File → Open**. Browse to **Long Pier → cmd → opening.go**. Check that the path includes **Long Pier**. You can stay in Restricted Mode in VS Code.
5. Find these three lines between `const (` and `)`. A constant gives a value a name. Text after `//` is a note for the reader.

```go
openingGroup = runners // PIER 01 uses the Skitter walk
openingGap   = 20      // pixels of road before the next Skitter
piercePrice  = 1       // coins for Pierce wherever it is sold
```

**Missing opening.go?** An earlier preview may lack these rules. [Recover Lesson 6](06-fleet.md#recover-the-fleet) in the current development build and make a new copy. Keep your older project for its artwork.

## Follow one Skitter into the wave

The entity you saved in [Lesson 3](03-enemies.md#give-skitter-the-new-walk) supplies the walk. The wave decides how many times to use it. Open these files in the same **cmd** folder. Use **Ctrl+F** or **Command+F** on Mac to find each name. Press **Esc** to close Find.

| Look in | Find | What to follow |
|---|---|---|
| **walk.go** | `readWalk` | `Markers` locates the one Skitter at the entrance. `Walkers` supplies its two Patter poses and their durations. |
| **scout.go** | `runners` | This is the game's name for the Skitter group. Its number is 1. The `groups` list starts at zero, so the second number, **4**, is the group size. |
| **voyage.go** | `firstGroup` | The list starts with a spare zero for practice. The next entry, `openingGroup`, is **PIER 01**. In `brief` the game reads that entry into `trial`. |
| **game.go** | `groups[trial]` | `start` sends the first walker. In `walk`, `stage == 1` selects `openingGap`. The next walker enters once the previous one has walked that many pixels or has fallen. |
| **display.go** | `steps[stride]` | Each walking Skitter uses the current pose from the saved animation. |

Return to **opening.go**. Leave **manifest_assets.go** alone. SMS Engine generates that file from the project and can replace it during a build.

## Run the original wave

Use this sequence for **every** comparison. Release each key and wait for the new prompt. Z is Button 1 and X is Button 2.

1. In **Long Pier**, choose **Emulator → Build & Play**. From the empty left pad press **X**. Wait for **PIER 01**, **11** coins and **REFIT**.
2. Press **Z, Z** for a Bolt at the bend. From **START** press **Left**, then **Up**. Read the price beside **PIERCE**. It should be **1**.
3. Press **Z** to buy. You have **4** coins. Press **Right** for **START**, then **Z** to launch. Leave the second pad empty.
4. Watch the last Skitter enter. At **WIN** check for **8** coins and both hearts. Choose **Pause** on the emulator toolbar.

## Change the distance and the price

A plank is eight pixels wide. A gap of 20 pixels gives the leader two and a half planks before the next Skitter enters. At 40 it gets five. The Bolt still fires at the same rate. Pierce can hit a second target only when another walker is in range.

**Predict the outcome.** Will the last walker enter sooner or later? If Pierce costs one more coin and you still stop all four Skitters, how many coins will you take home?

1. Switch to **Long Pier → cmd → opening.go**. Double-click **20** beside `openingGap` and type **40**. Double-click **1** beside `piercePrice` and type **2**.
2. Press **Ctrl+S** or **Command+S** on Mac in the text editor. Keep the **.go** extension. Check the three lines against this result.

```go
openingGroup = runners // PIER 01 uses the Skitter walk
openingGap   = 40      // pixels of road before the next Skitter
piercePrice  = 2       // coins for Pierce wherever it is sold
```

![In Long Pier's opening.go select 20 and type 40, then replace Pierce's 1 with 2 and save.](images/07-opening/write.gif)

*Only the first campaign wave gets this gap. The price follows Pierce into every shop that sells the upgrade. Chisel still costs one coin.*

## Fix a broken name in Log

1. Try one deliberate mistake. Double-click `runners`, type `runnners` with **three** n's and save in the text editor. Return to **Emulator → Build & Play**.
2. Click **Log**. Find the latest **ERROR** row. In the example, `opening.go:7:17` means file **opening.go**, line **7**, column **17**. Your line may differ. The message `undefined: runnners` means Go couldn't find a group with that spelling.

![Introduce the extra n, save, try Build & Play and find the misspelled group and file in Log.](images/07-opening/typo.gif)

*The paused game can still show the previous build. Check Log before judging your new rules.*

3. Switch to **opening.go** and replace `runnners` with `runners`. Keep **40** and **2**. Save again. Return to **Emulator → Build & Play** and wait for the six-coin pier.

![Correct the group to runners, save, switch back to Emulator and rebuild Long Pier successfully.](images/07-opening/mend.gif)

*The opening board still looks the same. The new rules take effect when you enter the campaign and buy Pierce.*

## Compare the two runs

Repeat [the original inputs](#run-the-original-wave) starting from the rebuilt six-coin board. Stop at **PIERCE** to read the new price. After the first Skitter passes the empty pad, look back toward the entrance.

![In Long Pier, press X, build at the bend, choose Pierce for two coins and launch with three coins left.](images/07-opening/pricecheck.gif)

*Check for the arrow badge you made in Lesson 4. The counter at the top names all four Skitters even before they enter.*

| Check | Practice | Long Pier |
|---|---|---|
| Price of Pierce | 1 coin | 2 coins |
| After buying Bolt and Pierce | 4 coins | 3 coins |
| When the leader is about halfway along the straight | Four Skitters on the road | Three on the road, one waiting |
| After four kills | 8 coins and two hearts | 7 coins and two hearts |

Each kill earns one coin. The wider gap delays the last kill. The extra coin you spent explains the final balance. Press **Z** at the result to retry. Both versions return to eleven coins and two empty pads.

**Try one change at a time.** Put only `piercePrice` back to **1**. Save, rebuild and repeat. You should see the wide gaps and finish with **8** coins. Now put the price back to **2** and change only the gap to **20**. The tight group returns and you finish with **7**. Restore **40** and **2** and save.

## Return to Practice

1. Pause, close the file in your text editor and return to **Open folder → Tidewatch · Tower defense → Practice**. Check the name at the bottom left. Look for your painted Fleet pennant and Skitter's **Patter** walk.

![Pause the seven-coin victory in Long Pier and return through Tidewatch to Practice 06. Skitter still has the Patter animation.](images/07-opening/back.gif)

*The Practice shortcut still leads to the project you copied. Recovering a lesson changes that shortcut.*

2. Open that original project's **cmd → opening.go** in your text editor. Check for `runners`, **20** and **1**. Rebuild in SMS Engine and repeat the same wave. The four Skitters should bunch up again and leave you **8** coins.
3. Reopen **Long Pier** from **Recent projects**. Open its file again and check **40** and **2**. To share the experiment, save the code and project, then use **Save a project copy** and share the whole new folder. The private library holds reusable art and sound. The wave rules travel with the project.

## Recover the experiment

Choose **Open folder → Tidewatch · Tower defense → Recover Tidewatch → 7 · Design a wave in Go**. Choose **Open as new practice** with an unused name. This moves the Practice shortcut to a fresh project with the Lesson 6 artwork, the **40**-pixel gap and **2**-coin Pierce. Earlier projects stay in **Recent projects**. To start from **20** and **1** again, recover **6 · Bring the fleet home**.

[Return to Tidewatch](README.md) · [Try the full campaign](06-fleet.md#start-the-voyage) · [Build and play in SMS Engine](../smsengine-workspace.md)
