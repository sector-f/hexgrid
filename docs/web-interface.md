# From a design to a lit screen

This guide follows one design through the web interface: you pick a starting point, shape it, turn it into a photo of a glowing screen, and save it. The [command reference](../cmd/hexgrid/README.md#hexgrid-serve) describes every control in detail.

Start the server, and then open http://127.0.0.1:8080:

```sh
./hexgrid serve
```

## 1. Pick a starting point

Choose a generator on the first page. Its page opens with the **Start** group, which shows examples. Click one to load all of its settings, or press **New** (or the N key) until you like what you see.

![The Start group of the Kowloon page, with examples beside the preview](images/web-start.jpg)

The seed at the top decides everything that is random. While the lock is closed, the seed stays the same, so you can change the colors and the sizes without losing the design. Open the lock to get a new seed with every change.

## 2. Shape the design

The column on the left sorts the settings into groups:

| Group | What it changes |
| --- | --- |
| **Start** | Everything at once, with an example or with Start over. |
| **Shape** | What the generator draws. These settings differ from page to page. |
| **Color** | The palette, and the glow of the flat drawing. |
| **Backdrop** | The background, the grid, and the tiles behind the design. |
| **Canvas** | The size, the frame, and the wear. |
| **Screen** | How the design looks as a lit screen. Only some generators have this group. |

![The Shape group of the Breakout page, with five changed settings](images/web-shape.jpg)

A changed setting has a colored name and an arrow that resets it, and a dot marks its group. If you do not know where a setting is, press / and type a part of its name. The ? beside a title explains the section.

To see what else your settings can make, click **Variations**. It draws the design with nine other seeds, and a click on one of them uses it.

![Nine variations of the same settings](images/web-variations.jpg)

If a change does not work out, press Ctrl+Z.

## 3. Light it up

The switch above the preview has two sides. **Flat** shows the drawing, which is a vector image. **Screen** shows the same drawing as a photo of a lit screen behind glass. The switch changes only the preview, so you can use every group with both.

![The Screen group with the Old CRT look, and the open Export menu](images/web-screen.jpg)

In the **Screen** group, work from the top down:

1. Choose a **look**. Clean shows only the glow, and Old CRT adds scan lines and separated colors.
2. Set the **brightness of the parts**. A picture looks real if a few parts are bright and most are dim. *Preview only the light* shows just the light, without the glass and the glow.
3. Fine-tune the glow, the picture tube, and the glass. Zoom in to judge the small effects.

Color also has glow settings, but those belong to the flat drawing. The screen makes its own glow from the light of the parts.

## 4. Save it

**Export** has everything that you can save:

- **Drawing** is the flat SVG. It records every setting, including those of the Screen group, so you can go on later with **Open**.
- **Photo of the screen** is the JPG, at the resolution that you choose.
- **Light** is an SVG for the [`hexgrid screen`](../cmd/hexgrid/README.md#hexgrid-screen) command.

The browser also remembers the last settings of each page, and the address of the page holds them, so you can bookmark a design.

## 5. Change it by hand

**Edit by hand** opens a copy in the editor. Press S for the Select tool, and then drag a box around some items to select them. Drag the selection to move it, and the traces that end at a moved component follow it.

![A box selection in the editor](images/web-editor.jpg)

The editor has the same switch, looks, and Export menu. Its [section of the command reference](../cmd/hexgrid/README.md#editor) describes the tools and the layers.
