# Hearts

[Interface](../README.md) · [Drawing workflow](../../README.md) · [Game code](../../../../../../romkit/examples/grimoires/cmd/main.go)

![Top of the health display with three red hearts](concept.webp)

Keep three distinct hearts against dark blue, with gold trim and transparent outer corners. The bottom edge joins the [life counter](../lives/README.md).

## In the game

Check the upper left of every room at full health, after a hit and after healing. Patterns 180–181 supply the upper halves. Compare the bottom halves for both filled and empty hearts.
