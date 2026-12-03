import { router, useForm } from '@inertiajs/react';
import { KeyRound, Save, ShieldOff } from 'lucide-react';
import { useState } from 'react';

import PermissionPicker, { type PermissionOption } from '../../components/users/PermissionPicker';
import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import ConfirmDialog from '../../components/ui/ConfirmDialog';
import Field, { inputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';
import type { UserRow } from './Index';

type Pending = 'reset' | 'two-factor' | null;

export default function Edit({
    user,
    permissions,
}: {
    user: UserRow & { self: boolean };
    permissions: PermissionOption[];
}) {
    const form = useForm({ name: user.name, permissions: user.permissions, active: user.deactivated_at === null });
    const errors = form.errors as Record<string, string | undefined>;
    const [confirm, setConfirm] = useState<Pending>(null);
    const [busy, setBusy] = useState<Pending>(null);

    function submit(event: React.FormEvent) {
        event.preventDefault();
        form.put(`/users/${user.id}`);
    }

    function act(kind: Exclude<Pending, null>) {
        const options = {
            preserveScroll: true,
            onStart: () => setBusy(kind),
            onFinish: () => {
                setBusy(null);
                setConfirm(null);
            },
        };
        if (kind === 'reset') {
            router.post(`/users/${user.id}/password-reset`, {}, options);
        } else {
            router.delete(`/users/${user.id}/two-factor`, options);
        }
    }

    return (
        <AppLayout title={user.name} description={user.email}>
            <Card className="max-w-3xl" title="Bilgiler ve yetkiler">
                <form onSubmit={submit} className="flex flex-col gap-5">
                    <Field id="name" label="Ad soyad" error={errors.name} required>
                        <input
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            className={inputClass}
                        />
                    </Field>
                    {user.is_admin ? (
                        <p className="rounded-md border border-line bg-subtle px-3 py-2 text-sm text-ink-muted">
                            Yönetici bütün yetkilere sahiptir ve pasif yapılamaz.
                        </p>
                    ) : (
                        <>
                            <PermissionPicker
                                options={permissions}
                                value={form.data.permissions}
                                onChange={(value) => form.setData('permissions', value)}
                                error={errors.permissions}
                            />
                            <label className="flex items-start gap-3 text-sm">
                                <input
                                    type="checkbox"
                                    checked={form.data.active}
                                    onChange={(e) => form.setData('active', e.target.checked)}
                                    className="mt-0.5 size-4 accent-primary"
                                />
                                <span className="flex flex-col">
                                    <span className="font-medium">Aktif</span>
                                    <span className="text-xs text-ink-muted">
                                        Pasif kullanıcı giriş yapamaz; açık oturumu bir sonraki istekte kapanır.
                                        Kullanıcı silinmez, denetim kaydında adı kalır.
                                    </span>
                                </span>
                            </label>
                            {errors.active && <p className="text-sm text-danger-ink">{errors.active}</p>}
                        </>
                    )}
                    <div>
                        <Button type="submit" icon={Save} loading={form.processing}>
                            Kaydet
                        </Button>
                    </div>
                </form>
            </Card>

            {!user.self && (
                <Card className="max-w-3xl" title="Erişim">
                    <div className="flex flex-wrap gap-2">
                        <Button
                            variant="secondary"
                            icon={KeyRound}
                            onClick={() => setConfirm('reset')}
                            disabled={busy !== null}
                        >
                            Şifreyi sıfırla ve e-postayla gönder
                        </Button>
                        {user.two_factor && (
                            <Button
                                variant="danger-ghost"
                                icon={ShieldOff}
                                onClick={() => setConfirm('two-factor')}
                                disabled={busy !== null}
                            >
                                İki adımlı doğrulamayı kapat
                            </Button>
                        )}
                    </div>
                </Card>
            )}

            <ConfirmDialog
                open={confirm !== null}
                title={confirm === 'reset' ? 'Şifre sıfırlansın mı?' : 'İki adımlı doğrulama kapatılsın mı?'}
                confirmLabel={confirm === 'reset' ? 'Sıfırla' : 'Kapat'}
                loading={busy !== null}
                onConfirm={() => confirm && act(confirm)}
                onCancel={() => setConfirm(null)}
            >
                {confirm === 'reset'
                    ? 'Kullanıcının oturumları kapanır ve e-postasına yeni bir geçici şifre gider.'
                    : 'Telefonunu ve kurtarma kodlarını kaybetmiş bir kullanıcı içindir. Kullanıcı yalnızca şifresiyle girebilir.'}
            </ConfirmDialog>
        </AppLayout>
    );
}
