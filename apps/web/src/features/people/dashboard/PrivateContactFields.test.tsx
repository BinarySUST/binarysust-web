import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { PrivateContactFields } from "./PrivateContactFields";

describe("private contact fields", () => {
  it("shows a Person's phone, WhatsApp, registration number and blood group for editing", () => {
    const html = renderToString(
      <PrivateContactFields
        value={{ phone: "+8801712345678", whatsapp: "01812345678", registrationNo: "2021331042", bloodGroup: "AB-" }}
        onChange={() => {}}
        errors={{ registrationNo: "use the digits of the SUST registration number" }}
      />,
    );
    expect(html).toContain('value="+8801712345678"');
    expect(html).toContain('value="01812345678"');
    expect(html).toContain('value="2021331042"');
    expect(html).toMatch(/<option value="AB-" selected="">/);
    expect(html).toContain("Never published");
    expect(html).toContain("use the digits of the SUST registration number");
  });

  it("offers every blood group and an unknown choice", () => {
    const html = renderToString(
      <PrivateContactFields
        value={{ phone: null, whatsapp: null, registrationNo: null, bloodGroup: null }}
        onChange={() => {}}
        errors={{}}
      />,
    );
    for (const g of ["A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"]) expect(html).toContain(`<option value="${g}">`);
    expect(html).toMatch(/<option value="" selected="">Not known/);
  });
});
