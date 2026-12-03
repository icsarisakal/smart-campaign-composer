import { Component, type ErrorInfo, type ReactNode } from 'react';

type Source = 'boundary' | 'window' | 'promise';

// reportError sends a browser error to /api/client-errors, which logs it to Loki.
// Reporting never throws: a failed report must not cause another error.
export function reportError(source: Source, error: unknown, componentStack?: string) {
    const err = error instanceof Error ? error : new Error(String(error));
    const body = JSON.stringify({
        message: err.message || String(error),
        stack: err.stack ?? '',
        component_stack: componentStack ?? '',
        url: window.location.href,
        source,
    });

    try {
        const sent = navigator.sendBeacon?.('/api/client-errors', new Blob([body], { type: 'application/json' }));
        if (!sent) {
            void fetch('/api/client-errors', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body,
                keepalive: true,
            }).catch(() => undefined);
        }
    } catch {
        // Nothing more to do; the error stays in the console.
    }
}

// listenForErrors reports errors no component caught.
export function listenForErrors() {
    window.addEventListener('error', (event) => reportError('window', event.error ?? event.message));
    window.addEventListener('unhandledrejection', (event) => reportError('promise', event.reason));
}

// ErrorBoundary shows a message instead of a blank page when a page fails to render,
// and reports the error.
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
    state = { failed: false };

    static getDerivedStateFromError() {
        return { failed: true };
    }

    componentDidCatch(error: Error, info: ErrorInfo) {
        reportError('boundary', error, info.componentStack ?? undefined);
    }

    render() {
        if (this.state.failed) {
            return (
                <div
                    role="alert"
                    className="rounded-lg border border-danger/30 bg-danger-soft p-6 text-sm text-danger-ink"
                >
                    <p className="font-semibold">Bu sayfa gösterilemedi.</p>
                    <p className="mt-1">Hata kaydedildi. Sayfayı yenileyip tekrar deneyin.</p>
                </div>
            );
        }

        return this.props.children;
    }
}
