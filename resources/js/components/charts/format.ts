// Chart colours: the first slots of the validated categorical order (dataviz
// reference palette), assigned in fixed order and never cycled.
export const series = ['#257de0', '#f47230', '#00b894', '#f2a600'] as const;

export const ink = { primary: '#1c1917', secondary: '#78716c', grid: '#e7e5e4' } as const;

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

// formatBucket labels a time bucket in Istanbul time: the clock for buckets under a
// day, the date otherwise.
export function formatBucket(at: string, bucketSeconds: number) {
    const options: Intl.DateTimeFormatOptions =
        bucketSeconds < 86400
            ? { hour: '2-digit', minute: '2-digit', timeZone: 'Europe/Istanbul' }
            : { day: 'numeric', month: 'short', timeZone: 'Europe/Istanbul' };

    return new Date(at).toLocaleString('tr-TR', options);
}
