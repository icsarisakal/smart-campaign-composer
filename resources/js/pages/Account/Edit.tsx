import { Form, usePage } from '@inertiajs/react';
import { KeyRound, ShieldCheck, ShieldOff, TriangleAlert } from 'lucide-react';

import type { SharedProps } from '../../abilities';
import Badge from '../../components/ui/Badge';
import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Field, { inputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    mustChangePassword: boolean;
    twoFactor: {
        enabled: boolean;
        pending: { secret: string; qr: string } | null;
        recovery_codes_left?: number;
    };
    recoveryCodes: string[] | null;
}

export default function Edit({ mustChangePassword, twoFactor, recoveryCodes }: Props) {
    const user = usePage<SharedProps>().props.auth?.user;

    return (
        <AppLayout title="Hesabım" description={user && `${user.name} · ${user.email}`}>
            {mustChangePassword && (
                <div
                    role="alert"
                    className="flex max-w-3xl items-start gap-3 rounded-md border border-warning/30 bg-warning-soft px-4 py-3 text-sm text-warning-ink"
                >
                    <TriangleAlert aria-hidden className="mt-0.5 size-4 shrink-0" />
                    <p>
                        Geçici bir şifreyle giriş yaptınız. Devam etmek için kendi şifrenizi belirleyin; mevcut şifre
                        alanına e-postayla gelen geçici şifreyi yazın.
                    </p>
                </div>
            )}

            <Card
                className="max-w-3xl"
                title="Şifre"
                description="Şifreniz değişince diğer cihazlardaki oturumlarınız kapanır."
            >
                <Form
                    action="/account/password"
                    method="put"
                    resetOnSuccess
                    resetOnError
                    className="flex flex-col gap-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field id="current_password" label="Mevcut şifre" error={errors.current_password} required>
                                <input
                                    name="current_password"
                                    type="password"
                                    autoComplete="current-password"
                                    className={inputClass}
                                />
                            </Field>
                            <Field
                                id="password"
                                label="Yeni şifre"
                                hint="En az 10 karakter; harf ve rakam içermeli."
                                error={errors.password}
                                required
                            >
                                <input
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    className={inputClass}
                                />
                            </Field>
                            <Field
                                id="password_confirmation"
                                label="Yeni şifre (tekrar)"
                                error={errors.password_confirmation}
                                required
                            >
                                <input
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    className={inputClass}
                                />
                            </Field>
                            <div>
                                <Button type="submit" icon={KeyRound} loading={processing}>
                                    Şifreyi değiştir
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Card>

            {!mustChangePassword && <TwoFactor twoFactor={twoFactor} recoveryCodes={recoveryCodes} />}
        </AppLayout>
    );
}

function TwoFactor({ twoFactor, recoveryCodes }: Pick<Props, 'twoFactor' | 'recoveryCodes'>) {
    return (
        <Card
            className="max-w-3xl"
            title="İki adımlı doğrulama (TOTP)"
            titleExtra={
                twoFactor.enabled ? (
                    <Badge tone="success" icon={ShieldCheck}>
                        Açık
                    </Badge>
                ) : (
                    <Badge>Kapalı</Badge>
                )
            }
            description="İsteğe bağlı. Açıkken girişte şifreye ek olarak doğrulama uygulamanızdaki (Google Authenticator, 1Password, Authy…) kod istenir."
        >
            {recoveryCodes && recoveryCodes.length > 0 && <RecoveryCodes codes={recoveryCodes} />}

            {twoFactor.enabled ? (
                <div className="flex flex-col gap-5">
                    <p className="text-sm text-ink-muted">
                        Kalan kurtarma kodu: <strong className="text-ink">{twoFactor.recovery_codes_left ?? 0}</strong>
                    </p>
                    <PasswordAction
                        action="/account/two-factor/recovery-codes"
                        method="post"
                        label="Yeni kurtarma kodları oluştur"
                        variant="secondary"
                        icon={KeyRound}
                    />
                    <PasswordAction
                        action="/account/two-factor"
                        method="delete"
                        label="İki adımlı doğrulamayı kapat"
                        variant="danger"
                        icon={ShieldOff}
                    />
                </div>
            ) : twoFactor.pending ? (
                <div className="flex flex-col gap-5">
                    <ol className="list-inside list-decimal text-sm text-ink-muted">
                        <li>Doğrulama uygulamanızla QR kodu okutun ya da anahtarı elle girin.</li>
                        <li>Uygulamanın gösterdiği 6 haneli kodu aşağıya yazıp onaylayın.</li>
                    </ol>
                    <div className="flex flex-wrap items-center gap-6">
                        <img
                            src={twoFactor.pending.qr}
                            alt="İki adımlı doğrulama QR kodu"
                            className="size-44 rounded-md border border-line bg-white p-2"
                        />
                        <div className="flex flex-col gap-1 text-sm">
                            <span className="text-ink-muted">Anahtar</span>
                            <code className="rounded bg-subtle px-2 py-1 font-mono text-xs break-all">
                                {twoFactor.pending.secret}
                            </code>
                        </div>
                    </div>
                    <Form
                        action="/account/two-factor/confirmation"
                        method="post"
                        resetOnError
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field id="code" label="Doğrulama kodu" error={errors.code} required>
                                    <input
                                        name="code"
                                        inputMode="numeric"
                                        autoComplete="one-time-code"
                                        className={`${inputClass} max-w-48 font-mono tracking-widest`}
                                    />
                                </Field>
                                <div>
                                    <Button type="submit" icon={ShieldCheck} loading={processing}>
                                        Onayla ve aç
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                </div>
            ) : (
                <Form action="/account/two-factor" method="post">
                    {({ processing }) => (
                        <Button type="submit" icon={ShieldCheck} loading={processing}>
                            İki adımlı doğrulamayı aç
                        </Button>
                    )}
                </Form>
            )}
        </Card>
    );
}

function RecoveryCodes({ codes }: { codes: string[] }) {
    return (
        <div className="flex flex-col gap-3 rounded-md border border-warning/30 bg-warning-soft p-4 text-sm">
            <p className="font-medium text-warning-ink">
                Kurtarma kodlarınız. Bunlar yalnızca şimdi gösteriliyor; güvenli bir yere kaydedin. Telefonunuza
                erişemezseniz her biri bir kez giriş için kullanılabilir.
            </p>
            <ul className="grid grid-cols-2 gap-2 font-mono sm:grid-cols-4">
                {codes.map((code) => (
                    <li key={code} className="rounded bg-surface px-2 py-1 text-center">
                        {code}
                    </li>
                ))}
            </ul>
        </div>
    );
}

function PasswordAction({
    action,
    method,
    label,
    variant,
    icon,
}: {
    action: string;
    method: 'post' | 'delete';
    label: string;
    variant: 'secondary' | 'danger';
    icon: typeof KeyRound;
}) {
    const id = action.replaceAll('/', '-');

    return (
        <Form action={action} method={method} resetOnSuccess resetOnError className="flex flex-wrap items-end gap-3">
            {({ errors, processing }) => (
                <>
                    <Field
                        id={`${id}-password`}
                        label="Mevcut şifre"
                        error={errors.password}
                        className="min-w-64 flex-1"
                    >
                        <input name="password" type="password" autoComplete="current-password" className={inputClass} />
                    </Field>
                    <Button type="submit" variant={variant} icon={icon} loading={processing}>
                        {label}
                    </Button>
                </>
            )}
        </Form>
    );
}
