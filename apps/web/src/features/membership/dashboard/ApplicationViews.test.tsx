import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { applications, status } from "../fixtures";
import { ApplicationDetails, ApplicationsTable } from "./ApplicationViews";

const clean = (html: string) => html.replace(/<!-- -->/g, "").replace(/&#x27;/g, "'");
const options = status.open.options;

describe("review table", () => {
  const html = clean(
    renderToString(
      <ApplicationsTable
        applications={[applications.pending, applications.member, applications.rejected]}
        options={options}
        onOpen={() => {}}
      />,
    ),
  );

  it("lists each application with its department, status and organising answer", () => {
    expect(html).toContain("Nusrat Jahan");
    expect(html).toContain("nusrat@example.com");
    expect(html).toContain("Computer Science and Engineering");
    expect(html).toContain("2025-26");
    expect(html).toContain("Pending");
    expect(html).toContain("Rejected");
  });

  it("shows the known-email hint only where the email matches a Person", () => {
    expect(html).toContain("Member since 2025");
    expect(html.match(/Member since/g)).toHaveLength(1);
  });
});

describe("detail panel", () => {
  const render = (a: Parameters<typeof ApplicationDetails>[0]["application"]) =>
    clean(renderToString(<ApplicationDetails application={a} options={options} actions={<button>Act</button>} />));

  it("shows every detail of the application", () => {
    const html = render(applications.pending);
    for (const s of [
      "Nusrat Jahan",
      "nusrat@example.com",
      "+8801712345678",
      "01812345678",
      "2025331042",
      "Computer Science and Engineering",
      "2025-26",
      "O+",
      "Competitive programming",
      "Robotics",
      "C++",
      "Python",
      "Looking forward to it.",
      "Wants to help organise on-site programs",
    ]) {
      expect(html).toContain(s);
    }
    expect(html).toContain("No Person has this email yet");
  });

  it("offers the decision actions only while the application is pending", () => {
    expect(render(applications.pending)).toContain("<button>Act</button>");
    expect(render(applications.rejected)).not.toContain("<button>Act</button>");
  });

  it("shows the known-email hint with the Person", () => {
    const html = render(applications.member);
    expect(html).toContain("Member since 2025");
    expect(html).toContain("@mitu");
  });

  it("shows who rejected it and why", () => {
    const html = render(applications.rejected);
    expect(html).toContain("Rejected");
    expect(html).toContain("Not a SUST student");
    expect(html).toContain("Reviewer");
  });
});
