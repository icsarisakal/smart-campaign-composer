import type { Permission } from '../../abilities';

export interface PermissionOption {
    name: Permission;
    label: string;
    description: string;
}

// PermissionPicker lists every part of the application as a checkbox. Permissions are
// given per user; there are no roles.
export default function PermissionPicker({
    options,
    value,
    onChange,
    disabled = false,
    error,
}: {
    options: PermissionOption[];
    value: Permission[];
    onChange: (value: Permission[]) => void;
    disabled?: boolean;
    error?: string;
}) {
    function toggle(name: Permission, checked: boolean) {
        onChange(checked ? [...value, name] : value.filter((p) => p !== name));
    }

    return (
        <fieldset className="flex flex-col gap-3" disabled={disabled}>
            <legend className="mb-1 text-sm font-medium text-ink">Yetkiler</legend>
            <div className="flex gap-3 text-sm">
                <button
                    type="button"
                    className="text-primary-ink underline-offset-2 hover:underline disabled:opacity-50"
                    onClick={() => onChange(options.map((o) => o.name))}
                    disabled={disabled}
                >
                    Tümünü seç
                </button>
                <button
                    type="button"
                    className="text-ink-muted underline-offset-2 hover:underline disabled:opacity-50"
                    onClick={() => onChange([])}
                    disabled={disabled}
                >
                    Temizle
                </button>
            </div>
            <div className="grid gap-2 sm:grid-cols-2">
                {options.map((option) => (
                    <label
                        key={option.name}
                        className="flex items-start gap-3 rounded-md border border-line p-3 text-sm has-checked:border-primary/40 has-checked:bg-primary-soft"
                    >
                        <input
                            type="checkbox"
                            checked={value.includes(option.name)}
                            onChange={(e) => toggle(option.name, e.target.checked)}
                            className="mt-0.5 size-4 accent-primary"
                        />
                        <span className="flex flex-col gap-0.5">
                            <span className="font-medium text-ink">{option.label}</span>
                            <span className="text-xs text-ink-muted">{option.description}</span>
                        </span>
                    </label>
                ))}
            </div>
            {error && <p className="text-sm text-danger-ink">{error}</p>}
        </fieldset>
    );
}
