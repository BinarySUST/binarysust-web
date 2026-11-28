// The A4 poster for the club's tent at organising week: the name set in type, a large QR code for /join and that
// URL as text. Printed with the browser's print dialog; the toolbar (screen only) also downloads the code alone.
// It needs no API call, so it opens even while the server sleeps. Black on white in both themes.
import { BRAND } from "@binarysust/ui/lib/brand";
import { Button, buttonVariants } from "@binarysust/ui/components/button";
import { svgToPng } from "qr/dom.js";
import { joinQr } from "../poster";

const PRINT_CSS = "@page { size: A4 portrait; margin: 0; }";
const FILE = "binary-sust-join-qr";

export function PosterPage() {
  const qr = joinQr();
  const shown = qr.url.replace(/^https?:\/\//, "");

  function downloadSvg() {
    const href = URL.createObjectURL(new Blob([qr.svg], { type: "image/svg+xml" }));
    save(href, `${FILE}.svg`);
    URL.revokeObjectURL(href);
  }

  async function downloadPng() {
    // A whole number of pixels per module (about 1000px across) keeps every module edge sharp.
    const side = Math.ceil(1000 / qr.matrix.length) * qr.matrix.length;
    save(await svgToPng(qr.svg, side, side), `${FILE}.png`);
  }

  return (
    <div className="min-h-dvh bg-ground-2 print:bg-white">
      <style>{PRINT_CSS}</style>
      <div className="no-print mx-auto flex max-w-[210mm] flex-wrap items-center gap-3 px-4 py-6">
        <a href="/dashboard/applications" className={buttonVariants({ variant: "ghost" })}>
          Back to Applications
        </a>
        <span className="ml-auto flex flex-wrap gap-3">
          <Button variant="outline" onClick={downloadSvg}>
            Download SVG
          </Button>
          <Button variant="outline" onClick={() => void downloadPng()}>
            Download PNG
          </Button>
          <Button onClick={() => window.print()}>Print poster</Button>
        </span>
      </div>
      <main
        id="main"
        className="mx-auto mb-10 flex aspect-[210/297] w-full max-w-[210mm] flex-col items-center justify-between bg-white px-[14mm] py-[18mm] text-center text-black print:m-0 print:h-[297mm] print:w-[210mm] print:max-w-none"
      >
        <header>
          <p className="display text-[clamp(2.5rem,9vw,4.5rem)] leading-none">{BRAND.name}</p>
          <p className="meta mt-3 text-base text-black">{BRAND.motto}</p>
        </header>
        <h1 className="display text-[clamp(1.75rem,6vw,3rem)]">{`Scan to join ${BRAND.name}`}</h1>
        {/* The SVG is generated here from the configured site URL, never from user input. */}
        <div
          role="img"
          aria-label={`QR code for ${shown}`}
          className="w-[70%] [&>svg]:block [&>svg]:h-auto [&>svg]:w-full"
          dangerouslySetInnerHTML={{ __html: qr.svg }}
        />
        <p className="meta text-[clamp(1.125rem,3.5vw,1.75rem)] text-black">{shown}</p>
      </main>
    </div>
  );
}

function save(href: string, name: string) {
  const a = document.createElement("a");
  a.href = href;
  a.download = name;
  a.click();
}
