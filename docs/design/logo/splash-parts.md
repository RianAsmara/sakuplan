# Splash parts: Saku Samping

Geometry for the animated splash as Android vector `pathData`. Viewport **494 x 499.7**: the pocket's own box, which is
297..791 x 292..791.7 on the 1080 canvas of `saku-samping.svg`, moved to 0,0.

At 96 dp wide the pocket is 97.11 dp high (0.194332 dp for each unit). `mobile/assets/splash-icon.png` shows lining and
cloth at that size, centred in 192 dp, so an animated pocket of 96 x 97.11 dp in the centre lies exactly over it.

Draw in this order: lining, coin, cloth.

| Part | Fill | Shape |
|---|---|---|
| Lining | `#003F38` | path below |
| Coin | `#F2C14E` | circle, centre 307.8, 186.2, radius 150.1 |
| Coin shade | `#D99A2B` | same circle, radial gradient below |
| Cloth | `#FFFFFF` | path below |

## Lining

```
M165.3,0 H408.5 A85.5,85.5 0 0 1 494,85.5 V328.7 A328.7,328.7 0 0 1 165.3,0 Z
```

It reaches 3.8 units under the cloth, so no line of background shows between them. That part is never visible.

## Coin, at rest

```
M157.7,186.2 A150.1,150.1 0 0 1 457.9,186.2 A150.1,150.1 0 0 1 157.7,186.2 Z
```

To start fully above the pocket, move it up by at least 336.3 units (65.4 dp). The cloth must stay on top of it.

## Coin shade

Radial gradient, centre 494, 0, radius 324.9 (the edge of the cloth):

| Offset | Colour |
|---|---|
| 0 | `#00D99A2B` |
| 0.84 | `#00D99A2B` |
| 1 | `#FFD99A2B` |

The colours are Android `#AARRGGBB`. Drawn over the plain coin this gives the same picture as the icon. The shade belongs
to the cloth, not to the coin: fade it in as the coin lands, otherwise a falling coin carries a dark edge.

## Cloth

```
M85.5,0 H169.1 A324.9,324.9 0 0 0 494,324.9 V328.7 A171,171 0 0 1 323,499.7 H171 A171,171 0 0 1 0,328.7 V85.5 A85.5,85.5 0 0 1 85.5,0 Z
```
