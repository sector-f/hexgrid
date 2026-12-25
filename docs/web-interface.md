# From a design to a lit screen

This guide shows you how to make a picture in the web interface. You pick a starting point, change the design, turn it into a photo of a glowing screen, and save the result. The [command reference](../cmd/hexgrid/README.md#hexgrid-serve) describes every control in detail.

Start the server, and then open http://127.0.0.1:8080:

```sh
./hexgrid serve
```

## 1. Pick a starting point

Choose a generator on the first page. Its page opens with the **Start** group, which shows examples. Click an example to load all of its settings. You can also click **New** or press the N key to draw a new random design, and you can repeat this until you like what you see.

![The Start group of the Kowloon page, which shows examples beside the preview](images/web-start.jpg)

The generator uses the seed at the top of the page for all of its random choices, so the same seed and the same settings always give the same design. While the lock beside the seed is closed, the page keeps the seed, and you can change the colors and the sizes without losing the design. If you open the lock, the page picks a new seed after every change.

## 2. Shape the design

The buttons on the left side of the page open the groups of settings:

| Group | What it changes |
| --- | --- |
| **Start** | All settings at once. You can load an example here, or restore the default settings with Start over. |
| **Shape** | The things that the generator draws. Each generator has different settings here. |
| **Color** | The palette and the glow of the flat drawing. |
| **Backdrop** | The background, the grid, and the tiles behind the design. |
| **Canvas** | The size, the frame, and the wear. |
| **Screen** | The look of the design on a lit screen. Only some generators have this group. |

![The Shape group of the Breakout page after five settings were changed](images/web-shape.jpg)

When you change a setting, the page colors the name of the setting and shows an arrow beside it. Click the arrow to reset the setting. The page also puts a dot on the button of every group that contains a changed setting. If you do not know where a setting is, press / and type a part of its name. Click the ? beside a title to read an explanation of that section.

To see other designs with the same settings, click **Variations**. The page then draws your settings with nine other seeds. Click one of these designs to use its seed.

![Nine variations of the same settings](images/web-variations.jpg)

If you do not like a change, press Ctrl+Z to undo it.

## 3. Light it up

Use the switch above the preview to choose what the preview shows. If you choose **Flat**, you see the drawing, which is a vector image. If you choose **Screen**, you see the same drawing as a photo of a lit screen behind glass. The switch changes only the preview, so you can use every group of settings with either choice.

![The Screen group with the Old CRT look, next to the open Export menu](images/web-screen.jpg)

In the **Screen** group, work from the top down:

1. Choose a **look**. For example, Clean shows only the glow, and Old CRT adds scan lines and separated colors.
2. Set the **brightness of the parts**. A picture looks more realistic if a few parts are bright and most parts are dim. To see only the light that the parts give off, turn on *Preview only the light*. The preview then leaves out the glow and the glass.
3. Fine-tune the glow, the picture tube, and the glass. Zoom in to judge the small effects.

The Color group also has glow settings, but they change only the flat drawing. The screen preview calculates its own glow from the brightness of the parts.

## 4. Save it

Click **Export** to open a menu with the three files that you can save:

- **Drawing** saves the flat drawing as an SVG. The file records every setting, including the settings of the Screen group. To continue working on the design later, click **Open** and choose this file.
- **Photo of the screen** saves the picture of the lit screen as a JPG with the resolution that you choose.
- **Light** saves an SVG of the light that the parts give off. You need this file only if you want to run the [`hexgrid screen`](../cmd/hexgrid/README.md#hexgrid-screen) command.

Your browser also saves the last settings of each page and restores them when you come back. The address of the page contains the settings as well, so you can bookmark the address to keep a design.

## 5. Change it by hand

Click **Edit by hand** to open a copy of the design in the editor. Press S to choose the Select tool, and then drag a box around some items to select them. Drag the selection to move it. When you move a component, the editor also moves the ends of the traces that are connected to it.

![A box selection in the editor](images/web-editor.jpg)

The editor has the same preview switch, looks, and Export menu as the pages of the generators. The [editor section of the command reference](../cmd/hexgrid/README.md#editor) describes the tools and the layers.
