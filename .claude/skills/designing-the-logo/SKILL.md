---
name: designing-the-logo
description: Use when creating, changing, judging or exporting the SakuPlan logo, launcher icon, themed icon, splash artwork or favicon.
---

# Designing the logo

The mark is one idea made of two or three solid shapes, in the manner of Google's own launcher icons: flat colour, soft
geometry, a little depth where one piece lies over another. It must be recognised at 24 px by someone who never saw it.

## What it has to say

SakuPlan tells a person how much of their money is safe to spend until payday, after bills and savings are set apart.
*Saku* is a pocket, *plan* a plan. The ideas worth drawing:

- **Set apart**: part of the money is tucked away, part is free. This is what the app does and no wallet app says it.
- **Pocket**: near, personal, everyday. Not a bank, vault, shield or safe.
- **Until payday**: a stretch of time that closes and begins again.
- **Calm**: the user leaves the screen knowing, not worrying.

Write the idea as one sentence before drawing. If the sentence needs "and" twice, the mark has too much in it.

## Form

| Rule | Value |
|---|---|
| Shapes | 2 or 3 filled shapes. A line is a shape with a thickness of at least 5 of 108 units |
| Construction | Circles, straight edges and one family of corner radii; equal shapes are exactly equal |
| Depth | A lighter and darker tone of one hue where pieces overlap, or one soft contact shadow inside the artwork |
| Colour | `#006B5E` and `#00574D` greens, their light tints, white, and at most one warm accent (`#F2C14E` family). Pocket lining `#003F38`, shade on the coin `#D99A2B` |
| Counter-forms | Every gap still open at 24 px |

"Not too vector" means it feels like cut and laid material, not like clip art: no outline around shapes, no uniform
stroke drawing, no many small details, no glossy bubble, no long shadow, no mesh of gradients.

Start again when the result reads as a shield, badge, bank card, piggy bank, dollar or Rp sign, growth arrow, generic
wallet, envelope, map pin, letter in a circle, or as a mark that exists already. Check that last one with an image or
web search for the shape in plain words ("green pocket app icon"), without the name of the product, and compare with
large Indonesian money apps.

## Canvas (Android adaptive icon)

Work on 1080 x 1080, 10 units for each dp of the 108 dp layer.

- Middle 720 (72 dp) is what a launcher shows. Middle circle of 660 (66 dp) is never cut: everything that carries meaning
  stays in it. The mark itself is between 480 and 660 wide.
- Background and foreground are separate layers. No mask, no rounded corners, no shadow around the outline.
- The monochrome layer is one colour with transparency. Design it on purpose; pieces that differ only in colour merge.
- Centre by eye: the weight of a shape, not its box.

## Steps

1. Read `docs/DESIGN.md` (colour, tone) and look at the mark in use (`mobile/assets/icon.png`).
2. Write at least six ideas, each one sentence and one line on how the shapes say it. Drop the ones on the list above.
3. Draw the best three in VectorCraft, each in its own new document. The app may be open with the user's work: never
   change, close or save a document you did not create.
4. Judge each at 1080, 192, 48 and 24 px, in circle and rounded square, in monochrome on light and dark, and in greyscale.
   Look at the pictures. Fix or drop.
5. Ask of each picture, without the title: what is it? If the honest answer is not the idea, redraw.
6. Make one sheet with the three side by side: large, in a row at real sizes among neutral placeholder icons, monochrome.
7. Recommend one and say what is weak about it. The product owner chooses; the app is changed only after that.

## Files

| File | Content |
|---|---|
| `docs/design/logo/<concept>.svg` | Editable source: `background`, `foreground` groups, 1080 view box |
| `docs/design/logo/<concept>-mono.svg` | Monochrome layer |
| `docs/design/logo/PHILOSOPHY.md` | The idea, construction, colours, what to avoid, in half a page for each concept |

After the choice, `mobile/assets/`: `icon.png` 1024 full square without transparency; `android-icon-foreground.png`,
`-background.png`, `-monochrome.png` 1024 with the 108 dp canvas; `favicon.png` 48; `splash-icon.png` artwork within the
circle of its own width (see Splash screen in `docs/DESIGN.md`). A new icon reaches phones only in a new APK.
