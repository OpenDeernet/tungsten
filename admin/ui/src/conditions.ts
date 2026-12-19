// When a VisibleWhen field shows. The server applies the same rules (form.go).
import type { FieldSpec } from './api';

export type Condition = NonNullable<FieldSpec['when']>;

export const holds = (c: Condition, value: unknown) => c.values.some((v) => String(v) === String(value ?? ''));

// conditionsOf lists what must hold for a field to show: its VisibleWhen,
// and that of the field it looks at, which is no answer while it is hidden.
export function conditionsOf(field: FieldSpec, form: FieldSpec[]): Condition[] {
    const out: Condition[] = [];
    for (let f: FieldSpec | undefined = field; f?.when && out.length < form.length; ) {
        const when: Condition = f.when;
        out.push(when);
        f = form.find((x) => x.name === when.field);
    }
    return out;
}
