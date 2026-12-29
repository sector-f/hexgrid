# From a design to a lit screen

This guide shows you how to make a picture in the web interface. You pick a starting point, change the design, turn it into a photo of a glowing screen, and save the result. The [command reference](../cmd/hexgrid/README.md#hexgrid-serve) describes every control in detail.

Start the server:

```sh
./hexgrid serve
```

Then open http://127.0.0.1:8080 in your browser.

## 1. Pick a starting point

Choose a generator on the first page. If you want to make a wallpaper or a poster, first choose its size in the **Made for** menu of the **Start** group. The generator draws a different design on a canvas with another shape, so choose the size before you look for a design that you like.

The **Start** group also shows examples. Click an example to load all of its settings. An example has its own canvas size, so choose your size again after you click one. To draw a new random design, click **New** or press the N key.

![The examples in the Start group of the Kowloon page](images/web-start.jpg)

The generator bases all of its random choices on the seed at the top of the page. The same seed and the same settings always give the same design. While the lock beside the seed is closed, the page keeps the seed when you change a setting. While the lock is open, the page picks a new seed after every change.

## 2. Shape the design

The buttons on the left side of the page open the groups of settings:

| Group | What it changes |
| --- | --- |
| **Start** | All settings at once. You can load an example or restore the default settings. |
| **Shape** | The things that the generator draws. Each generator has different settings here. |
| **Color** | The palette and the glow of the flat drawing. |
| **Backdrop** | The background, the grid, and the tiles behind the design. |
| **Canvas** | The size, the frame, and the wear. |
| **Screen** | The look of the design on a lit screen. Only some generators have this group. |

To make the settings wider or narrower, drag their right edge. To hide them and see a larger preview, click the button with the two arrows beside the search field. Click the thin bar on the left side of the window to show them again.

![The Shape group of the Breakout page after five settings were changed](images/web-shape.jpg)

When you change a setting, the page colors the name of the setting and shows an arrow beside it. Click the arrow to reset the setting. The page also puts a dot on the button of every group that contains a changed setting. If you do not know where a setting is, press / and type a part of its name. Click the ? beside a title to read an explanation of that section.

To see other designs with the same settings, click **Variations**. The page then draws your settings with nine other seeds. Click one of these designs to use its seed.

![Nine variations of the same settings](images/web-variations.jpg)

If you do not like a change, press Ctrl+Z to undo it.

## 3. Light it up

Use the switch above the preview to choose what the preview shows. Choose **Flat** to see the vector drawing. Choose **Screen** to see the drawing as a photo of a lit screen behind glass. The switch does not change any settings.

![The Old CRT look and the Export menu](images/web-screen.jpg)

In the **Screen** group, work from the top down:

1. Choose a **look**. For example, choose Clean to see only the glow. Choose Old CRT to add scan lines and separated colors.
2. Set the **brightness of the parts**. A picture looks more realistic if a few parts are bright and most parts are dim. If the background has a color that you want to see, such as the green of a circuit board, increase **Background light**. A value of about 0.5 looks similar to the flat drawing. To see only the light that the parts give off, turn on *Preview only the light*. The preview then leaves out the glow and the glass.
3. Fine-tune the glow, the picture tube, and the glass. Zoom in to judge the small effects. On the Console and Deco pages, set **Applies to** to *Displays* to give each display a tube or a glass of its own and to keep the rest of the picture sharp.

The glow settings in the Color group change only the flat drawing. The screen preview calculates its own glow from the brightness of the parts.

## 4. Compare versions

Click **Stage** or press the K key to keep the current version in a list on the right of the preview. Then change some settings, and stage the next version. Each version lists its own values of the settings that differ between the versions. A value is bold if it differs from the value of the version that the page shows.

- To switch between the versions, press the left and right arrow keys or click a version. The preview keeps the zoom, so you can zoom in on a detail and compare it. The page also loads the settings of the version. You can continue from there.
- To see two versions side by side, click **Wipe** or press the W key. Drag the divider or the slider below the preview. The left side keeps its version while you change settings, and the right side shows the changes.

![Two versions of the Kowloon page with the divider between them](images/web-versions.jpg)

Your browser keeps the staged versions of each page until you delete them. To delete a version, show it and click the × in its corner. The page then shows the next version in the list. If you delete the last one in the list, the page shows the one before it.

## 5. Save it

Click **Export** to open a menu with the files that you can save:

- **Drawing** saves the flat drawing as an SVG. The file records every setting, including the settings of the Screen group. To continue working on the design later, click **Open** and choose this file.
- **Picture** saves a picture with an exact number of pixels. Click *Save flat* to save the flat drawing, or *Save screen* to save the photo of the lit screen. Choose PNG to keep every pixel exactly, or JPG to get a smaller file. The **Size** menu lists the sizes of common screens if your canvas has their shape. You can also choose a resolution or enter a width. The menu shows about how much memory the server uses at most for the photo of the screen. If a large picture takes too long, click **Cancel** above the preview.
- **Light** saves an SVG of the light that the parts give off. You need this file only if you want to run the [`hexgrid screen`](../cmd/hexgrid/README.md#hexgrid-screen) command.

Your browser also saves the last settings of each page and restores them when you come back. The address of the page also contains the settings. Bookmark the address to keep a design.

## 6. Change it by hand

Click **Open in editor** to open a copy of the design in the editor. Press S to choose the Select tool. Drag a box around some items to select them. Drag the selection to move it. When you move a component, the editor also moves the ends of the traces that are connected to it.

![A box selection in the editor](images/web-editor.jpg)

The editor has the same preview switch, looks, versions, and Export menu as the pages of the generators. The [editor section of the command reference](../cmd/hexgrid/README.md#editor) describes the tools and the layers.
