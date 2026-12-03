import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';

import { buttonClass } from '../components/ui/Button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-dvh items-center justify-center bg-canvas px-6 text-ink">
            <main className="flex max-w-md flex-col items-center gap-4 text-center">
                <p className="text-5xl font-semibold tracking-tight text-primary tabular-nums">{error.status}</p>
                <p className="text-ink-muted">{error.message}</p>
                <Link href="/dashboard" className={buttonClass('secondary')}>
                    <ArrowLeft aria-hidden className="size-4" />
                    Dashboard&apos;a dön
                </Link>
            </main>
        </div>
    );
}
