// The QR code on the printed /join poster. It always points at /join (never at one drive), so one printed
// poster works for every Membership Drive; outside a drive, scanning it shows the closed state.
import encodeQR, { type QrOpts } from "qr";
import { SITE_URL } from "~/lib/site";

/** High error correction (30%): a crease, a smudge or tape over a corner still scans. 4-module quiet zone. */
const OPTS: QrOpts = { ecc: "high", border: 4 };

export type JoinQr = {
  /** The public URL the code encodes, also printed under it for phones that can't scan. */
  url: string;
  /** Dark modules, quiet zone included. */
  matrix: boolean[][];
  /** Standalone black-on-white SVG of the code alone (no width/height: it scales to its box). */
  svg: string;
};

export function joinQr(origin: string = SITE_URL): JoinQr {
  const url = `${origin}/join`;
  return { url, matrix: encodeQR(url, "raw", OPTS), svg: onWhite(encodeQR(url, "svg", OPTS)) };
}

/** The library's SVG has a transparent background; a code on a dark banner would not scan, so paint it white. */
const onWhite = (svg: string) => svg.replace(/^(<svg[^>]*>)/, '$1<rect width="100%" height="100%" fill="#fff"/>');
