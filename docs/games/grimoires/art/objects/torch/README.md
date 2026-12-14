# Torch

[Objects and hazards](../README.md) · [Drawing workflow](../../README.md)

![Tapered blue flame above a narrow stone bracket](concept.webp)

Keep the narrow bracket still while the flame moves. Pairs of torches frame places to inspect.

## In the game

Compare the [flicker](../../../../../images/grimoires-torches.gif) in the dungeon and chamber. [Game code](../../../../../../romkit/examples/grimoires/cmd/main.go) uses `flameFrames` and `animateTorches` to alternate shared patterns in opposite phases.
