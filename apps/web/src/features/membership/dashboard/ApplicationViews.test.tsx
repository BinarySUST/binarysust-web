import { renderToString } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { applications, status } from "../fixtures";
import { ApplicationDetails, ApplicationsTable, BulkApproveBar } from "./ApplicationViews";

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

describe("bulk approve", () => {
  it("puts a checkbox only on the rows the review passes a select cell for", () => {
    const html = clean(
      renderToString(
        <ApplicationsTable
          applications={[applications.pending, applications.rejected]}
          options={options}
          onOpen={() => {}}
          selectHead="Select"
          select={(a) => (a.status === "pending" ? <input type="checkbox" aria-label={`Select ${a.fullName}`} /> : null)}
        />,
      ),
    );
    expect(html).toContain("Select Nusrat Jahan");
    expect(html).not.toContain("Select Prank Name");
  });

  it("shows how many are selected and offers to approve them", () => {
    const html = clean(renderToString(<BulkApproveBar count={3} onApprove={() => {}} onClear={() => {}} />));
    expect(html).toContain("3 selected");
    expect(html).toContain("Approve 3");
  });

  it("won't approve more than one bulk approval takes, and says why", () => {
    const at = clean(renderToString(<BulkApproveBar count={90} onApprove={() => {}} onClear={() => {}} />));
    expect(at).not.toMatch(/ disabled=""/);
    expect(at).not.toContain("Approve at most");
    const over = clean(renderToString(<BulkApproveBar count={91} onApprove={() => {}} onClear={() => {}} />));
    expect(over).toMatch(/<button[^>]* disabled=""[^>]*>Approve 91/);
    expect(over).toContain("Approve at most 90 at once");
  });

  it("stays out of the way with nothing selected, but still shows the last result", () => {
    expect(renderToString(<BulkApproveBar count={0} onApprove={() => {}} onClear={() => {}} />)).toBe("");
    const html = clean(
      renderToString(<BulkApproveBar count={0} onApprove={() => {}} onClear={() => {}} summary="Approved 2 applications." />),
    );
    expect(html).toContain("Approved 2 applications.");
    expect(html).not.toContain("Approve 0");
  });
});

describe("approved application", () => {
  it("shows the decision and the Person it made", () => {
    const html = clean(renderToString(<ApplicationDetails application={applications.approved} options={options} />));
    expect(html).toContain("Approved");
    expect(html).toContain("@tanvir-ahmed");
  });
});
