import { Form } from '@inertiajs/react';
import { LogIn } from 'lucide-react';

import Button from '../../components/ui/Button';
import Field, { inputClass } from '../../components/ui/Field';
import AuthLayout from '../../layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout
            title="Giriş yap"
            description="Hesabınızı yönetici açar; ilk girişte e-postanıza gelen geçici şifreyi kullanın."
        >
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <Field id="email" label="E-posta" error={errors.email} required>
                            <input name="email" type="email" autoComplete="username" autoFocus className={inputClass} />
                        </Field>
                        <Field id="password" label="Şifre" error={errors.password} required>
                            <input
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                className={inputClass}
                            />
                        </Field>
                        <label className="flex items-center gap-2 text-sm text-ink-muted">
                            <input name="remember" type="checkbox" className="size-4 accent-primary" />
                            Beni hatırla
                        </label>
                        <Button type="submit" icon={LogIn} loading={processing} className="w-full">
                            Giriş yap
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
