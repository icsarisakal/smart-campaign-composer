import { useForm } from '@inertiajs/react';
import { Send } from 'lucide-react';

import type { Permission } from '../../abilities';
import PermissionPicker, { type PermissionOption } from '../../components/users/PermissionPicker';
import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Field, { inputClass } from '../../components/ui/Field';
import AppLayout from '../../layouts/AppLayout';

export default function Create({ permissions }: { permissions: PermissionOption[] }) {
    const form = useForm({ name: '', email: '', permissions: [] as Permission[] });
    const errors = form.errors as Record<string, string | undefined>;

    function submit(event: React.FormEvent) {
        event.preventDefault();
        form.post('/users');
    }

    return (
        <AppLayout
            title="Kullanıcı ekle"
            description="Kaydedince kullanıcıya geçici bir şifre e-postayla gönderilir (yerelde Mailpit: http://127.0.0.1:8025). Şifre 72 saat geçerlidir ve ilk girişte değiştirilmesi istenir."
        >
            <Card className="max-w-3xl">
                <form onSubmit={submit} className="flex flex-col gap-5">
                    <Field id="name" label="Ad soyad" error={errors.name} required>
                        <input
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                            autoComplete="off"
                            className={inputClass}
                        />
                    </Field>
                    <Field id="email" label="E-posta" error={errors.email} required>
                        <input
                            type="email"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                            autoComplete="off"
                            className={inputClass}
                        />
                    </Field>
                    <PermissionPicker
                        options={permissions}
                        value={form.data.permissions}
                        onChange={(value) => form.setData('permissions', value)}
                        error={errors.permissions}
                    />
                    <div>
                        <Button type="submit" icon={Send} loading={form.processing}>
                            Kullanıcıyı ekle ve şifreyi gönder
                        </Button>
                    </div>
                </form>
            </Card>
        </AppLayout>
    );
}
