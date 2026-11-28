import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { PosterPage } from "./PosterPage";

describe("the /join poster page", () => {
  const html = renderToString(<PosterPage />);

  it("sets the club name in type and asks people to scan", () => {
    expect(html).toContain("Binary SUST");
    expect(html).toContain("Scan to join Binary SUST");
  });

  it("shows the QR code as SVG with the URL under it for phones that can't scan", () => {
    expect(html).toMatch(/<svg[^>]*viewBox="0 0 41 41"/);
    expect(html).toContain("www.binarysust.org/join");
  });

  it("offers printing and SVG and PNG downloads", () => {
    expect(html).toContain("Print poster");
    expect(html).toContain("Download SVG");
    expect(html).toContain("Download PNG");
  });
});
