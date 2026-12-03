// Chart colours: the first slots of the validated categorical order (dataviz
// reference palette), assigned in fixed order and never cycled.
export const series = ['#257de0', '#f47230', '#00b894', '#f2a600'] as const;

// Axis and grid inks: the ink, ink-subtle and line tokens of app.css.
export const ink = { primary: '#0f172a', secondary: '#64748b', grid: '#e2e8f0' } as const;

const percent = new Intl.NumberFormat('tr-TR', {
    style: 'percent',
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
});
const integer = new Intl.NumberFormat('tr-TR');
const money = new Intl.NumberFormat('tr-TR', { style: 'currency', currency: 'TRY' });

export const formatPercent = (share: number | null | undefined) => (share == null ? '–' : percent.format(share));
export const formatNumber = (n: number) => integer.format(n);
export const formatMoney = (n: number) => money.format(n);

const dateTimeStyles = {
    short: { dateStyle: 'short', timeStyle: 'short' },
    medium: { dateStyle: 'medium', timeStyle: 'short' },
    seconds: { dateStyle: 'short', timeStyle: 'medium' },
} as const satisfies Record<string, Intl.DateTimeFormatOptions>;

// formatDateTime shows a timestamp in Istanbul time, wherever the browser is.
export function formatDateTime(at: string, style: keyof typeof dateTimeStyles = 'medium') {
    return new Date(at).toLocaleString('tr-TR', { timeZone: 'Europe/Istanbul', ...dateTimeStyles[style] });
}

// formatBucket labels a time bucket in Istanbul time: the clock for buckets under a
// day, the date otherwise.
export function formatBucket(at: string, bucketSeconds: number) {
    const options: Intl.DateTimeFormatOptions =
        bucketSeconds < 86400
            ? { hour: '2-digit', minute: '2-digit', timeZone: 'Europe/Istanbul' }
            : { day: 'numeric', month: 'short', timeZone: 'Europe/Istanbul' };

    return new Date(at).toLocaleString('tr-TR', options);
}
