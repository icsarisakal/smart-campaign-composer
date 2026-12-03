import { Form } from '@inertiajs/react';
import { Save } from 'lucide-react';

import Button from '../../components/ui/Button';
import Card from '../../components/ui/Card';
import Field, { FieldError, inputClass } from '../../components/ui/Field';
import Table, { td, tdNum, th, thNum } from '../../components/ui/Table';
import AppLayout from '../../layouts/AppLayout';

type Model = 'claude-opus-5-5' | 'claude-sonnet-5-5' | 'claude-haiku-5-5';

interface ModelOption {
    value: Model;
    label: string;
    price: string;
    description: string;
}

interface Props {
    settings: { model: Model; fallback: Model | '' };
    models: ModelOption[];
    usage: { model: string; calls: number; cost: string }[] | null;
}

export default function AI({ settings, models, usage }: Props) {
    return (
        <AppLayout
            title="AI ayarları"
            description="Claude'un hangi modelle çalışacağını ve maliyetini buradan yönetin."
        >
            <Form action="/settings/ai" method="put" className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <Card
                            title="Model"
                            description="Plan, segment, içerik ve özet adımları bu modelle üretilir. Değişiklik bir sonraki çağrıdan itibaren geçerlidir. Fiyatlar 1 milyon token başına girdi / çıktı."
                        >
                            <fieldset>
                                <legend className="sr-only">Model</legend>
                                <div className="grid gap-3 sm:grid-cols-3">
                                    {models.map((option) => (
                                        <label
                                            key={option.value}
                                            className="flex flex-col gap-2 rounded-lg border border-line bg-surface p-4 transition-colors duration-150 hover:border-line-strong has-checked:border-primary has-checked:bg-primary-soft has-checked:ring-1 has-checked:ring-primary"
                                        >
                                            <span className="flex items-center gap-2">
                                                <input
                                                    type="radio"
                                                    name="model"
                                                    value={option.value}
                                                    defaultChecked={option.value === settings.model}
                                                    className="size-4"
                                                />
                                                <span className="text-sm font-semibold">{option.label}</span>
                                            </span>
                                            <span className="text-xs font-medium text-ink tabular-nums">
                                                {option.price}
                                            </span>
                                            <span className="text-xs text-ink-muted">{option.description}</span>
                                        </label>
                                    ))}
                                </div>
                            </fieldset>
                            <FieldError message={errors.model} />
                        </Card>

                        <Card
                            title="Yedek model"
                            description="Ana model isteği reddederse ya da tekrar denemelere rağmen ulaşılamazsa istek bu modelle bir kez daha denenir. Ana modelle aynı seçilirse yedek kapalı sayılır."
                        >
                            <Field id="fallback" label="Yedek model" error={errors.fallback} className="max-w-xs">
                                <select name="fallback" defaultValue={settings.fallback} className={inputClass}>
                                    {models.map((option) => (
                                        <option key={option.value} value={option.value}>
                                            {option.label}
                                        </option>
                                    ))}
                                    <option value="">Kapalı</option>
                                </select>
                            </Field>
                        </Card>

                        <div>
                            <Button type="submit" icon={Save} loading={processing}>
                                {processing ? 'Kaydediliyor…' : 'Kaydet'}
                            </Button>
                        </div>
                    </>
                )}
            </Form>

            <Card title="Son 30 gün">
                {usage && usage.length > 0 ? (
                    <Table
                        head={
                            <>
                                <th className={th}>Model</th>
                                <th className={thNum}>Çağrı</th>
                                <th className={thNum}>Maliyet (USD)</th>
                            </>
                        }
                    >
                        {usage.map((row) => (
                            <tr key={row.model}>
                                <td className={td}>{row.model}</td>
                                <td className={tdNum}>{row.calls}</td>
                                <td className={tdNum}>{row.cost}</td>
                            </tr>
                        ))}
                    </Table>
                ) : (
                    <p className="text-sm text-ink-muted">Henüz AI çağrısı yok.</p>
                )}
            </Card>
        </AppLayout>
    );
}
