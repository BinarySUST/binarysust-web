// The Membership Application form. Single column so it works at 360px; checked on the client with the server's
// rules (../rules.ts), and the server's 422 field errors land on the same inputs.
import { type FormEvent, type KeyboardEvent, type ReactNode, useId, useState } from "react";
import { ApiError, useWaking } from "@binarysust/api-client";
import { Button } from "@binarysust/ui/components/button";
import { Checkbox } from "@binarysust/ui/components/checkbox";
import { Input } from "@binarysust/ui/components/input";
import { Label } from "@binarysust/ui/components/label";
import { NativeSelect, NativeSelectOptGroup, NativeSelectOption } from "@binarysust/ui/components/native-select";
import { Textarea } from "@binarysust/ui/components/textarea";
import { Icon } from "~/components/Icon";
import { type Draft, LIMITS, blankDraft, validateApplication } from "../rules";
import { type MembershipStatus, submitApplication } from "../status";
import type { Outcome } from "./JoinView";

// Form order, so the first problem gets focus.
const ORDER = [
  "fullName",
  "email",
  "phone",
  "whatsapp",
  "registrationNo",
  "department",
  "session",
  "bloodGroup",
  "interests",
  "otherInterest",
  "skills",
  "comments",
] as const;

type Department = MembershipStatus["options"]["departments"][number];

/** Departments grouped by school, in the order the server lists them. */
function bySchool(departments: Department[]): [string, Department[]][] {
  const groups = new Map<string, Department[]>();
  for (const d of departments) groups.set(d.school, [...(groups.get(d.school) ?? []), d]);
  return [...groups];
}

export function JoinForm({ status, onOutcome }: { status: MembershipStatus; onOutcome: (o: Outcome) => void }) {
  const { options } = status;
  const [d, setD] = useState<Draft>(blankDraft);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const waking = useWaking();
  const base = useId();
  const id = (name: string) => `${base}-${name}`;

  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => {
    setD((prev) => ({ ...prev, [k]: v }));
    if (errors[k]) setErrors(({ [k]: _drop, ...rest }) => rest);
  };

  function focusFirst(errs: Record<string, string>) {
    const first = ORDER.find((f) => errs[f]);
    if (first) document.getElementById(id(first))?.focus();
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    setFailure(null);
    const { body, errors: errs } = validateApplication(d, options);
    setErrors(errs);
    if (!body) {
      focusFirst(errs);
      return;
    }
    setBusy(true);
    try {
      await submitApplication(body);
      onOutcome("submitted");
    } catch (err) {
      if (err instanceof ApiError && err.code === "already_applied") onOutcome("already_applied");
      else if (err instanceof ApiError && err.code === "drive_closed") onOutcome("closed");
      else if (err instanceof ApiError && err.status === 422 && Object.keys(err.fields).length > 0) {
        setErrors(err.fields);
        focusFirst(err.fields);
      } else setFailure(err instanceof Error ? err.message : "Could not send your application. Try again in a moment.");
    } finally {
      setBusy(false);
    }
  }

  const field = (name: (typeof ORDER)[number]) => ({
    id: id(name),
    "aria-invalid": errors[name] ? true : undefined,
    "aria-describedby": errors[name] ? `${id(name)}-error` : undefined,
  });

  return (
    <form onSubmit={submit} noValidate className="sheet max-w-2xl space-y-6 px-5 py-6 sm:px-8 sm:py-8">
      <p className="meta text-ink-2">
        Applying to <span className="font-semibold text-ink">{status.label}</span>. No sign-in needed. Fields marked * are required.
      </p>

      <Row label="Full name *" htmlFor={id("fullName")} error={errors.fullName}>
        <Input
          {...field("fullName")}
          autoComplete="name"
          maxLength={LIMITS.name}
          value={d.fullName}
          onChange={(e) => set("fullName", e.target.value)}
        />
      </Row>
      <Row label="Email *" htmlFor={id("email")} error={errors.email} hint="Use the Google account you will sign in with later.">
        <Input
          {...field("email")}
          type="email"
          autoComplete="email"
          inputMode="email"
          value={d.email}
          onChange={(e) => set("email", e.target.value)}
        />
      </Row>
      <div className="grid gap-6 sm:grid-cols-2">
        <Row label="Phone *" htmlFor={id("phone")} error={errors.phone}>
          <Input
            {...field("phone")}
            type="tel"
            autoComplete="tel"
            inputMode="tel"
            value={d.phone}
            onChange={(e) => set("phone", e.target.value)}
          />
        </Row>
        <Row label="WhatsApp" htmlFor={id("whatsapp")} error={errors.whatsapp} hint="If it differs from your phone.">
          <Input {...field("whatsapp")} type="tel" inputMode="tel" value={d.whatsapp} onChange={(e) => set("whatsapp", e.target.value)} />
        </Row>
      </div>
      <Row
        label="Registration no. *"
        htmlFor={id("registrationNo")}
        error={errors.registrationNo}
        hint="10 or 12 digits, starting with your session year."
      >
        <Input
          {...field("registrationNo")}
          inputMode="numeric"
          autoComplete="off"
          value={d.registrationNo}
          onChange={(e) => set("registrationNo", e.target.value)}
        />
      </Row>
      <Row label="Department *" htmlFor={id("department")} error={errors.department}>
        <NativeSelect {...field("department")} value={d.department} onChange={(e) => set("department", e.target.value)}>
          <NativeSelectOption value="">Choose your department</NativeSelectOption>
          {bySchool(options.departments).map(([school, departments]) => (
            <NativeSelectOptGroup key={school} label={school}>
              {departments.map((o) => (
                <NativeSelectOption key={o.value} value={o.value}>
                  {o.label}
                </NativeSelectOption>
              ))}
            </NativeSelectOptGroup>
          ))}
        </NativeSelect>
      </Row>
      <div className="grid gap-6 sm:grid-cols-2">
        <Row label="Session *" htmlFor={id("session")} error={errors.session}>
          <NativeSelect {...field("session")} value={d.session} onChange={(e) => set("session", e.target.value)}>
            <NativeSelectOption value="">Choose</NativeSelectOption>
            {options.sessions.map((s) => (
              <NativeSelectOption key={s.year} value={String(s.year)}>
                {s.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </Row>
        <Row label="Blood group *" htmlFor={id("bloodGroup")} error={errors.bloodGroup}>
          <NativeSelect {...field("bloodGroup")} value={d.bloodGroup} onChange={(e) => set("bloodGroup", e.target.value)}>
            <NativeSelectOption value="">Choose</NativeSelectOption>
            {options.bloodGroups.map((g) => (
              <NativeSelectOption key={g} value={g}>
                {g}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </Row>
      </div>

      <fieldset aria-describedby={errors.interests ? `${id("interests")}-error` : undefined} className="space-y-3">
        <legend className="text-sm font-semibold text-ink-2">Fields of interest *</legend>
        <div id={id("interests")} tabIndex={-1} className="grid gap-x-6 gap-y-3 sm:grid-cols-2">
          {options.interests.map((o) => {
            const checked = d.interests.includes(o.value);
            return (
              <Label key={o.value} className="flex min-h-8 items-center gap-3 font-normal text-ink">
                <Checkbox
                  checked={checked}
                  onCheckedChange={(on) => set("interests", on ? [...d.interests, o.value] : d.interests.filter((i) => i !== o.value))}
                />
                {o.label}
              </Label>
            );
          })}
        </div>
        <ErrorText id={`${id("interests")}-error`} error={errors.interests} />
        <Row label="Other" htmlFor={id("otherInterest")} error={errors.otherInterest} hint="Something not on the list.">
          <Input
            {...field("otherInterest")}
            maxLength={LIMITS.otherInterest}
            value={d.otherInterest}
            onChange={(e) => set("otherInterest", e.target.value)}
          />
        </Row>
      </fieldset>

      <Row label="Skills" htmlFor={id("skills")} error={errors.skills} hint="Type a skill and press Enter or comma.">
        <Tags id={id("skills")} invalid={Boolean(errors.skills)} value={d.skills} onChange={(v) => set("skills", v)} />
      </Row>
      <Row label="Comments" htmlFor={id("comments")} error={errors.comments}>
        <Textarea
          {...field("comments")}
          rows={3}
          maxLength={LIMITS.comments}
          value={d.comments}
          onChange={(e) => set("comments", e.target.value)}
        />
      </Row>

      <Label className="flex items-start gap-3 font-normal text-ink">
        <Checkbox className="mt-1" checked={d.organisingHelp} onCheckedChange={(on) => set("organisingHelp", on)} />
        <span>I am interested in helping organise the club's on-site programs.</span>
      </Label>

      <div className="space-y-3 border-t border-line pt-6">
        <Button type="submit" disabled={busy} className="w-full sm:w-auto">
          {busy ? "Sending…" : "Send application"}
        </Button>
        {busy && waking && <p className="text-sm text-ink-2">Waking the server (up to a minute)…</p>}
        {failure && (
          <p role="alert" className="flex items-center gap-2 text-sm font-medium text-danger">
            <Icon name="alert" size={16} /> {failure}
          </p>
        )}
      </div>
    </form>
  );
}

function Row({
  label,
  htmlFor,
  error,
  hint,
  children,
}: {
  label: string;
  htmlFor: string;
  error?: string;
  hint?: string;
  children: ReactNode;
}) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={htmlFor} className="text-sm font-semibold text-ink-2">
        {label}
      </Label>
      {children}
      {error ? <ErrorText id={`${htmlFor}-error`} error={error} /> : hint && <p className="text-sm text-ink-3">{hint}</p>}
    </div>
  );
}

function ErrorText({ id, error }: { id: string; error?: string }) {
  if (!error) return null;
  return (
    <p id={id} className="flex items-center gap-1.5 text-sm font-semibold text-danger">
      <Icon name="alert" size={14} /> {error}
    </p>
  );
}

/** Free-form tags: Enter or comma adds what was typed; each tag has a remove button. */
function Tags({ id, invalid, value, onChange }: { id: string; invalid: boolean; value: string[]; onChange: (v: string[]) => void }) {
  const [text, setText] = useState("");
  const add = () => {
    const t = text.trim().replace(/,$/, "").trim();
    if (t && !value.some((v) => v.toLowerCase() === t.toLowerCase())) onChange([...value, t]);
    setText("");
  };
  const onKey = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" || e.key === ",") {
      e.preventDefault();
      add();
    } else if (e.key === "Backspace" && !text && value.length > 0) onChange(value.slice(0, -1));
  };
  return (
    <div className="space-y-2">
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-2" aria-label="Your skills">
          {value.map((t) => (
            <li key={t} className="flex items-center gap-1 rounded-[4px] border border-line bg-panel py-0.5 pr-1 pl-2 text-sm">
              {t}
              <button
                type="button"
                onClick={() => onChange(value.filter((v) => v !== t))}
                className="grid size-6 place-items-center text-ink-3 hover:text-ink"
                aria-label={`Remove ${t}`}
              >
                <Icon name="close" size={14} />
              </button>
            </li>
          ))}
        </ul>
      )}
      <Input
        id={id}
        aria-invalid={invalid || undefined}
        aria-describedby={invalid ? `${id}-error` : undefined}
        maxLength={LIMITS.skill}
        enterKeyHint="enter"
        value={text}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={onKey}
        onBlur={add}
        placeholder="e.g. Python"
      />
    </div>
  );
}
