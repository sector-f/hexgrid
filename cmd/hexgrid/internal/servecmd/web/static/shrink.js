// drawnSize is the least length of the longer side of the large drawing, in pixels. At
// this size, most lines of a design are about as wide as a pixel or wider.
const drawnSize = 2000;

// linear holds the amount of light that each value of an sRGB color channel stands for,
// from 0 to 1.
const linear = Float64Array.from({ length: 256 }, (_, value) => {
  const share = value / 255;
  return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4;
});

// channel returns the value of an sRGB color channel for an amount of light.
function channel(light) {
  return 255 * (light <= 0.0031308 ? light * 12.92 : 1.055 * light ** (1 / 2.4) - 0.055);
}

// drawSmall draws image into canvas, which gets the size width by height in pixels.
// background is the color behind an image that is translucent.
//
// The lines of a small design are much thinner than a pixel. If the browser draws them,
// it mixes the sRGB values of the line and of the background, and thin bright lines
// become much too dark. drawSmall therefore draws the design large and then averages the
// light of the pixels, so that the small image is as bright as the large one.
export function drawSmall(canvas, image, width, height, background) {
  const factor = Math.max(Math.ceil(drawnSize / Math.max(width, height)), 1);
  const large = document.createElement('canvas');
  large.width = width * factor;
  large.height = height * factor;
  const largeContext = large.getContext('2d', { willReadFrequently: true });
  largeContext.fillStyle = background;
  largeContext.fillRect(0, 0, large.width, large.height);
  largeContext.drawImage(image, 0, 0, large.width, large.height);
  const from = largeContext.getImageData(0, 0, large.width, large.height).data;

  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext('2d');
  const small = context.createImageData(width, height);
  const to = small.data;
  const pixels = factor * factor;
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      // Add up the light of the square of large pixels that this small pixel covers.
      let red = 0;
      let green = 0;
      let blue = 0;
      for (let row = y * factor; row < (y + 1) * factor; row++) {
        for (let column = x * factor; column < (x + 1) * factor; column++) {
          const i = 4 * (row * large.width + column);
          red += linear[from[i]];
          green += linear[from[i + 1]];
          blue += linear[from[i + 2]];
        }
      }
      const i = 4 * (y * width + x);
      to[i] = channel(red / pixels);
      to[i + 1] = channel(green / pixels);
      to[i + 2] = channel(blue / pixels);
      to[i + 3] = 255;
    }
  }
  context.putImageData(small, 0, 0);
}
