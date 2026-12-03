import { CircleAlert, CircleCheck, X } from 'lucide-react';
import { useEffect, useState } from 'react';

interface Message {
    kind: 'toast' | 'error';
    text: string;
}

// FlashToast shows the flash message of the last visit. Success fades out after five
// seconds; an error stays until it is closed. Neither takes focus.
export default function FlashToast({ flash }: { flash: Record<string, unknown> }) {
    const [message, setMessage] = useState<Message | null>(null);

    useEffect(() => {
        if (typeof flash.error === 'string') {
            setMessage({ kind: 'error', text: flash.error });
        } else if (typeof flash.toast === 'string') {
            setMessage({ kind: 'toast', text: flash.toast });
        }
    }, [flash]);

    useEffect(() => {
        if (message?.kind !== 'toast') {
            return;
        }
        const timer = setTimeout(() => setMessage(null), 5000);
        return () => clearTimeout(timer);
    }, [message]);

    const error = message?.kind === 'error';

    return (
        <div className="pointer-events-none fixed inset-x-4 top-4 z-50 flex justify-end sm:left-auto sm:w-96">
            <div role={error ? 'alert' : 'status'} className="w-full">
                {message && (
                    <div
                        className={`pointer-events-auto flex items-start gap-3 rounded-lg border bg-surface p-4 text-sm shadow-lg ${
                            error ? 'border-danger/30' : 'border-success/30'
                        }`}
                    >
                        {error ? (
                            <CircleAlert aria-hidden className="mt-0.5 size-4 shrink-0 text-danger" />
                        ) : (
                            <CircleCheck aria-hidden className="mt-0.5 size-4 shrink-0 text-success" />
                        )}
                        <p className="flex-1 whitespace-pre-line">{message.text}</p>
                        <button
                            type="button"
                            onClick={() => setMessage(null)}
                            aria-label="Bildirimi kapat"
                            className="-m-1 rounded p-1 text-ink-subtle hover:bg-subtle hover:text-ink"
                        >
                            <X aria-hidden className="size-4" />
                        </button>
                    </div>
                )}
            </div>
        </div>
    );
}
