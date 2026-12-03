import { Form } from '@inertiajs/react';
import { ShieldCheck } from 'lucide-react';

import Button from '../../components/ui/Button';
import Field, { inputClass } from '../../components/ui/Field';
import AuthLayout from '../../layouts/AuthLayout';

// Setup creates the first user, the admin. It is reachable only until a user exists.
export default function Setup() {
    return (
        <AuthLayout
            title="İlk kurulum: yönetici hesabı"
            description="Bu kurulumda henüz kullanıcı yok. Oluşturacağınız hesap yönetici olur; diğer kullanıcıları ve yetkilerini Kullanıcılar sayfasından siz eklersiniz."
        >
            <Form
                action="/setup"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <Field id="name" label="Ad soyad" error={errors.name} required>
                            <input name="name" autoComplete="name" autoFocus className={inputClass} />
                        </Field>
                        <Field id="email" label="E-posta" error={errors.email} required>
                            <input name="email" type="email" autoComplete="username" className={inputClass} />
                        </Field>
                        <Field
                            id="password"
                            label="Şifre"
                            hint="En az 10 karakter; harf ve rakam içermeli."
                            error={errors.password}
                            required
                        >
                            <input name="password" type="password" autoComplete="new-password" className={inputClass} />
                        </Field>
                        <Field
                            id="password_confirmation"
                            label="Şifre (tekrar)"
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
                        <Button type="submit" icon={ShieldCheck} loading={processing} className="w-full">
                            Yönetici hesabını oluştur
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
