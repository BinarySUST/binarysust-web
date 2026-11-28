// A Person's private contact details. Like email they are never published: only people managers
// receive them from the API, and the public snapshot never carries them.
import { type BloodGroup, BLOOD_GROUPS, type Schemas, oneOf } from "@binarysust/api-client";
import { Input } from "@binarysust/ui/components/input";
import { NativeSelect } from "@binarysust/ui/components/native-select";
import { Field, orNull } from "~/dashboard/ui";

type PersonIn = Schemas["people.PersonIn"];
export type PrivateContact = Pick<PersonIn, "phone" | "whatsapp" | "registrationNo" | "bloodGroup">;

export const PRIVATE_FIELDS = ["phone", "whatsapp", "registrationNo", "bloodGroup"] as const;

export function PrivateContactFields({
  value,
  onChange,
  errors,
}: {
  value: PrivateContact;
  onChange: (patch: Partial<PrivateContact>) => void;
  errors: Partial<Record<keyof PrivateContact, string>>;
}) {
  return (
    <fieldset className="grid gap-5 rounded-lg border border-line p-5 sm:col-span-2 sm:grid-cols-2">
      <legend className="px-1 font-semibold text-ink">Private contact</legend>
      <p className="-mt-2 text-sm text-ink-3 sm:col-span-2">Never published. Only people who can edit people see these.</p>
      <Field label="Phone" error={errors.phone}>
        <Input type="tel" inputMode="tel" value={value.phone ?? ""} onChange={(e) => onChange({ phone: orNull(e.target.value) })} />
      </Field>
      <Field label="WhatsApp" error={errors.whatsapp}>
        <Input type="tel" inputMode="tel" value={value.whatsapp ?? ""} onChange={(e) => onChange({ whatsapp: orNull(e.target.value) })} />
      </Field>
      <Field label="Registration number" error={errors.registrationNo}>
        <Input
          inputMode="numeric"
          value={value.registrationNo ?? ""}
          onChange={(e) => onChange({ registrationNo: orNull(e.target.value) })}
        />
      </Field>
      <Field label="Blood group" error={errors.bloodGroup}>
        <NativeSelect
          value={value.bloodGroup ?? ""}
          onChange={(e) => onChange({ bloodGroup: e.target.value ? oneOf<BloodGroup>(BLOOD_GROUPS, e.target.value) : null })}
        >
          <option value="">Not known</option>
          {BLOOD_GROUPS.map((g) => (
            <option key={g} value={g}>
              {g}
            </option>
          ))}
        </NativeSelect>
      </Field>
    </fieldset>
  );
}
