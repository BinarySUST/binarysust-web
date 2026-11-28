import decodeQR from "qr/decode.js";
import { describe, expect, it } from "vitest";
import { joinQr } from "./poster";

const PX = 8; // pixels per module, as a phone camera would see a printed code

/** Paints a QR module matrix as RGBA pixels (black on white), the input a scanner decodes. */
function pixels(matrix: boolean[][]) {
  const size = matrix.length * PX;
  const data = new Uint8ClampedArray(size * size * 4).fill(255);
  matrix.forEach((row, y) =>
    row.forEach((dark, x) => {
      if (!dark) return;
      for (let dy = 0; dy < PX; dy++)
        for (let dx = 0; dx < PX; dx++) {
          const i = ((y * PX + dy) * size + x * PX + dx) * 4;
          data[i] = data[i + 1] = data[i + 2] = 0;
        }
    }),
  );
  return { width: size, height: size, data };
}

describe("the /join poster QR code", () => {
  it("scans to the site's public /join URL", () => {
    expect(decodeQR(pixels(joinQr().matrix))).toBe("https://www.binarysust.org/join");
  });

  it("prints the URL it encodes, for phones that can't scan", () => {
    expect(joinQr().url).toBe("https://www.binarysust.org/join");
  });

  it("follows the configured site origin", () => {
    expect(decodeQR(pixels(joinQr("https://club.example").matrix))).toBe("https://club.example/join");
  });

  // High error correction: a 12x12-module patch over the middle (tape, a smudge, a crease) still scans.
  // At quartile error correction this code no longer decodes.
  it("still scans with its middle covered", () => {
    const matrix = joinQr().matrix.map((row) => [...row]);
    const k = 12;
    const start = Math.floor((matrix.length - k) / 2);
    for (let y = start; y < start + k; y++) for (let x = start; x < start + k; x++) matrix[y]![x] = false;
    expect(decodeQR(pixels(matrix))).toBe("https://www.binarysust.org/join");
  });

  it("downloads as a standalone black-on-white SVG of the code alone", () => {
    const { svg } = joinQr();
    expect(svg).toMatch(/^<svg [^>]*xmlns="http:\/\/www\.w3\.org\/2000\/svg"/);
    expect(svg).toContain('<rect width="100%" height="100%" fill="#fff"/>');
    expect(svg).not.toMatch(/<text/);
  });

  it("draws an SVG that scans to the /join URL", () => {
    expect(decodeQR(pixels(svgModules(joinQr().svg)))).toBe("https://www.binarysust.org/join");
  });
});

/**
 * Reads the dark modules back out of the SVG: a viewBox in module units and one path of 1x1 squares, each a
 * subpath opened by M (absolute) or m (relative to the previous subpath's start, where Z returns the pen).
 */
function svgModules(svg: string): boolean[][] {
  const size = Number(/viewBox="0 0 (\d+) \1"/.exec(svg)?.[1]);
  const matrix = Array.from({ length: size }, () => Array<boolean>(size).fill(false));
  const d = /<path d="([^"]+)"/.exec(svg)?.[1] ?? "";
  let x = 0;
  let y = 0;
  for (const [, cmd, dx, dy] of d.matchAll(/([Mm])(-?\d+) (-?\d+)/g)) {
    x = cmd === "M" ? Number(dx) : x + Number(dx);
    y = cmd === "M" ? Number(dy) : y + Number(dy);
    matrix[y]![x] = true;
  }
  return matrix;
}
