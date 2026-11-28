import { describe, expect, it } from "vitest";
import { type Draft, blankDraft, validateApplication } from "./rules";
import { status } from "./fixtures";

const options = status.open.options;

const filled = (over: Partial<Draft> = {}): Draft => ({
  ...blankDraft(),
  fullName: "  Nusrat   Jahan ",
  email: " Nusrat@Example.com ",
  phone: "01712-345678",
  registrationNo: "2025-331 042",
  department: "CSE",
  session: "2025",
  bloodGroup: "O+",
  interests: ["competitive_programming"],
  skills: ["C++", " c++ ", "Python", ""],
  organisingHelp: true,
  ...over,
});

describe("validateApplication", () => {
  it("accepts a complete application and sends what the server stores", () => {
    const { body, errors } = validateApplication(filled(), options);
    expect(errors).toEqual({});
    expect(body).toEqual({
      fullName: "Nusrat Jahan",
      email: "nusrat@example.com",
      phone: "01712345678",
      whatsapp: null,
      registrationNo: "2025331042",
      department: "CSE",
      session: 2025,
      bloodGroup: "O+",
      interests: ["competitive_programming"],
      otherInterest: "",
      skills: ["C++", "Python"],
      comments: "",
      organisingHelp: true,
    });
  });

  it("names every missing required field", () => {
    const { body, errors } = validateApplication(blankDraft(), options);
    expect(body).toBeUndefined();
    expect(Object.keys(errors).sort()).toEqual(
      ["bloodGroup", "department", "email", "fullName", "interests", "phone", "registrationNo", "session"].sort(),
    );
  });

  it.each<[string, Partial<Draft>, string]>([
    ["a malformed email", { email: "nusrat@" }, "email"],
    ["a phone with too few digits", { phone: "12345" }, "phone"],
    ["a phone with letters", { phone: "call me" }, "phone"],
    ["a malformed WhatsApp number", { whatsapp: "nope" }, "whatsapp"],
    ["symbols in the registration number", { registrationNo: "20#5" }, "registrationNo"],
    ["letters in the registration number", { registrationNo: "2025331A42" }, "registrationNo"],
    ["a registration number of 9 digits", { registrationNo: "202533142" }, "registrationNo"],
    ["a registration number of 11 digits", { registrationNo: "20253310042" }, "registrationNo"],
    ["a registration number of 13 digits", { registrationNo: "2025331000042" }, "registrationNo"],
    ["a department not on the list", { department: "XYZ" }, "department"],
    ["a session outside the range", { session: "2010" }, "session"],
    ["an unknown blood group", { bloodGroup: "C+" }, "bloodGroup"],
    ["an interest not on the list", { interests: ["knitting"] }, "interests"],
    ["too many skills", { skills: Array.from({ length: 31 }, (_, i) => `skill ${i}`) }, "skills"],
    ["a skill that is too long", { skills: ["x".repeat(41)] }, "skills"],
    ["comments that are too long", { comments: "x".repeat(2001) }, "comments"],
  ])("rejects %s", (_, over, field) => {
    expect(validateApplication(filled(over), options).errors).toHaveProperty(field);
  });

  it("wants the registration number to start with the session year", () => {
    expect(validateApplication(filled({ registrationNo: "2024331042", session: "2026" }), options).errors).toEqual({
      registrationNo: "should start with your session year, 2026",
    });
  });

  it("accepts a 12-digit registration number", () => {
    const { body, errors } = validateApplication(filled({ registrationNo: "2020 331 00042", session: "2020" }), options);
    expect(errors).toEqual({});
    expect(body).toMatchObject({ registrationNo: "202033100042", session: 2020 });
  });

  it("treats WhatsApp as optional and counts Other as an interest", () => {
    const { body, errors } = validateApplication(
      filled({ whatsapp: "+880 1812 345678", interests: [], otherInterest: " Robotics " }),
      options,
    );
    expect(errors).toEqual({});
    expect(body).toMatchObject({ whatsapp: "+8801812345678", interests: [], otherInterest: "Robotics" });
  });
});
