import { Form } from '@inertiajs/react';
import { KeyRound } from 'lucide-react';
import { useState } from 'react';

import Button from '../../components/ui/Button';
import Field, { inputClass } from '../../components/ui/Field';
import AuthLayout from '../../layouts/AuthLayout';

export default function TwoFactorChallenge() {
    const [recovery, setRecovery] = useState(false);

    return (
        <AuthLayout
            title="İki adımlı doğrulama"
            description={
                recovery
                    ? 'Kurtarma kodlarınızdan birini girin. Her kod yalnızca bir kez kullanılabilir.'
                    : 'Doğrulama uygulamanızdaki 6 haneli kodu girin.'
            }
        >
            <Form action="/two-factor-challenge" method="post" resetOnError className="flex flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        {recovery ? (
                            <Field id="recovery_code" label="Kurtarma kodu" error={errors.recovery_code} required>
                                <input name="recovery_code" autoComplete="off" autoFocus className={inputClass} />
                            </Field>
                        ) : (
                            <Field id="code" label="Doğrulama kodu" error={errors.code} required>
                                <input
                                    name="code"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    autoFocus
                                    className={`${inputClass} font-mono tracking-widest`}
                                />
                            </Field>
                        )}
                        <Button type="submit" icon={KeyRound} loading={processing} className="w-full">
                            Doğrula
                        </Button>
                        <button
                            type="button"
                            onClick={() => setRecovery(!recovery)}
                            className="text-sm text-primary-ink underline-offset-2 hover:underline"
                        >
                            {recovery ? 'Doğrulama kodu kullan' : 'Kurtarma kodu kullan'}
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
